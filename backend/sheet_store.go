package main

import (
	"context"
	"encoding/json"
	"errors"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
)

type CharacterSheet struct {
	ID             string         `json:"id"`
	OwnerAccountID string         `json:"owner_account_id"`
	CampaignID     *string        `json:"campaign_id"`
	RulesVersion   int            `json:"rules_version"`
	Data           SheetData      `json:"data"`
	Modifiers      SheetModifiers `json:"modifiers"`
	Revision       int            `json:"revision"`
	CreatedAt      time.Time      `json:"created_at"`
	UpdatedAt      time.Time      `json:"updated_at"`
	ArchivedAt     *time.Time     `json:"archived_at"`
}

const sheetColumns = `id::text,owner_account_id::text,campaign_id::text,rules_version,data,revision,created_at,updated_at,archived_at`

func scanSheet(row pgx.Row) (CharacterSheet, error) {
	var s CharacterSheet
	var data []byte
	err := row.Scan(&s.ID, &s.OwnerAccountID, &s.CampaignID, &s.RulesVersion, &data, &s.Revision, &s.CreatedAt, &s.UpdatedAt, &s.ArchivedAt)
	if err != nil {
		return s, err
	}
	err = json.Unmarshal(data, &s.Data)
	s.Modifiers = s.Data.Modifiers()
	return s, err
}
func sheetDBError(err error) error {
	var pg *pgconn.PgError
	if errors.As(err, &pg) && pg.Code == "23505" {
		return ErrSlotTaken
	}
	if errors.As(err, &pg) && (pg.Code == "23503" || pg.Code == "22P02") {
		return ErrInvalidSheet
	}
	return err
}
func (s *Store) ListSheets(ctx context.Context, actorID string, archived bool, campaignID string) ([]CharacterSheet, error) {
	rows, err := s.pool.Query(ctx, `SELECT `+sheetColumns+` FROM character_sheets sh WHERE
		(sh.owner_account_id=$1 OR (sh.campaign_id IS NOT NULL AND sh.archived_at IS NULL AND EXISTS
			(SELECT 1 FROM campaign_memberships m WHERE m.campaign_id=sh.campaign_id AND m.account_id=$1)))
		AND (sh.archived_at IS NULL OR (sh.owner_account_id=$1 AND $2))
		AND ($3='' OR sh.campaign_id::text=$3)
		ORDER BY sh.updated_at DESC`, actorID, archived, campaignID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	list := []CharacterSheet{}
	for rows.Next() {
		item, e := scanSheet(rows)
		if e != nil {
			return nil, e
		}
		list = append(list, item)
	}
	return list, rows.Err()
}
func (s *Store) Sheet(ctx context.Context, id, actorID string) (CharacterSheet, error) {
	item, err := scanSheet(s.pool.QueryRow(ctx, `SELECT `+sheetColumns+` FROM character_sheets sh WHERE sh.id::text=$1 AND
		(sh.owner_account_id::text=$2 OR (sh.archived_at IS NULL AND sh.campaign_id IS NOT NULL AND EXISTS
			(SELECT 1 FROM campaign_memberships m WHERE m.campaign_id=sh.campaign_id AND m.account_id::text=$2)))`, id, actorID))
	if errors.Is(err, pgx.ErrNoRows) {
		return item, ErrNotFound
	}
	return item, err
}
func (s *Store) CreateSheet(ctx context.Context, actorID, ownerID string, campaignID *string, rules int, data SheetData) (CharacterSheet, error) {
	if rules != 2014 && rules != 2024 {
		return CharacterSheet{}, ErrInvalidSheet
	}
	if err := data.Validate(); err != nil {
		return CharacterSheet{}, err
	}
	if err := data.CheckDiceLimits(nil); err != nil {
		return CharacterSheet{}, err
	}
	if ownerID == "" {
		ownerID = actorID
	}
	if ownerID != actorID {
		if campaignID == nil {
			return CharacterSheet{}, ErrForbidden
		}
		var ok bool
		err := s.pool.QueryRow(ctx, `SELECT EXISTS(SELECT 1 FROM campaign_memberships dm JOIN campaign_memberships p USING(campaign_id)
			WHERE dm.campaign_id::text=$1 AND dm.account_id::text=$2 AND dm.role='dm'
			AND p.account_id::text=$3 AND p.role='player')`, *campaignID, actorID, ownerID).Scan(&ok)
		if err != nil {
			return CharacterSheet{}, err
		}
		if !ok {
			return CharacterSheet{}, ErrForbidden
		}
	}
	if campaignID != nil {
		if _, err := s.CampaignRole(ctx, *campaignID, ownerID); err != nil {
			return CharacterSheet{}, ErrForbidden
		}
	}
	raw, _ := json.Marshal(data)
	item, err := scanSheet(s.pool.QueryRow(ctx, `INSERT INTO character_sheets(owner_account_id,campaign_id,rules_version,data)
		VALUES($1,$2,$3,$4) RETURNING `+sheetColumns, ownerID, campaignID, rules, raw))
	return item, sheetDBError(err)
}
func (s *Store) CanEditSheet(ctx context.Context, item CharacterSheet, actorID string) bool {
	if item.ArchivedAt != nil {
		return false
	}
	if item.OwnerAccountID == actorID {
		return true
	}
	if item.CampaignID == nil {
		return false
	}
	role, err := s.CampaignRole(ctx, *item.CampaignID, actorID)
	return err == nil && role == string(RoleDM)
}
func (s *Store) UpdateSheet(ctx context.Context, id, actorID string, revision, rules int, data SheetData) (CharacterSheet, error) {
	item, err := s.Sheet(ctx, id, actorID)
	if err != nil {
		return item, err
	}
	if !s.CanEditSheet(ctx, item, actorID) {
		return item, ErrForbidden
	}
	if rules != 2014 && rules != 2024 {
		return item, ErrInvalidSheet
	}
	if err = data.Validate(); err != nil {
		return item, err
	}
	if err = data.CheckDiceLimits(&item.Data); err != nil {
		return item, err
	}
	if item.Data.HitPoints == 0 && data.HitPoints > 0 {
		data.DeathSaveSuccesses, data.DeathSaveFailures = 0, 0
	}
	raw, _ := json.Marshal(data)
	updated, err := scanSheet(s.pool.QueryRow(ctx, `UPDATE character_sheets SET data=$1,rules_version=$2,revision=revision+1,updated_at=now()
		WHERE id::text=$3 AND revision=$4 AND archived_at IS NULL RETURNING `+sheetColumns, raw, rules, id, revision))
	if errors.Is(err, pgx.ErrNoRows) {
		return item, ErrConflict
	}
	return updated, err
}
func (s *Store) AssignSheet(ctx context.Context, id, actorID string, revision int, campaignID *string) (CharacterSheet, error) {
	item, err := s.Sheet(ctx, id, actorID)
	if err != nil {
		return item, err
	}
	if !s.CanEditSheet(ctx, item, actorID) {
		return item, ErrForbidden
	}
	// Only the owner can move a sheet between campaigns. A DM may unassign within their campaign.
	if actorID != item.OwnerAccountID && (campaignID != nil || item.CampaignID == nil) {
		return item, ErrForbidden
	}
	if campaignID != nil {
		if _, err = s.CampaignRole(ctx, *campaignID, item.OwnerAccountID); err != nil {
			return item, ErrForbidden
		}
	}
	updated, err := scanSheet(s.pool.QueryRow(ctx, `UPDATE character_sheets SET campaign_id=$1,revision=revision+1,updated_at=now()
		WHERE id::text=$2 AND revision=$3 AND archived_at IS NULL RETURNING `+sheetColumns, campaignID, id, revision))
	if errors.Is(err, pgx.ErrNoRows) {
		return item, ErrConflict
	}
	return updated, sheetDBError(err)
}
func (s *Store) ArchiveSheet(ctx context.Context, id, actorID string, revision int) (CharacterSheet, error) {
	item, err := s.Sheet(ctx, id, actorID)
	if err != nil {
		return item, err
	}
	if !s.CanEditSheet(ctx, item, actorID) {
		return item, ErrForbidden
	}
	updated, err := scanSheet(s.pool.QueryRow(ctx, `UPDATE character_sheets SET campaign_id=NULL,archived_at=now(),revision=revision+1,updated_at=now()
		WHERE id::text=$1 AND revision=$2 AND archived_at IS NULL RETURNING `+sheetColumns, id, revision))
	if errors.Is(err, pgx.ErrNoRows) {
		return item, ErrConflict
	}
	return updated, err
}
func (s *Store) RestoreSheet(ctx context.Context, id, actorID string, revision int) (CharacterSheet, error) {
	item, err := s.Sheet(ctx, id, actorID)
	if err != nil {
		return item, err
	}
	if item.OwnerAccountID != actorID || item.ArchivedAt == nil {
		return item, ErrForbidden
	}
	updated, err := scanSheet(s.pool.QueryRow(ctx, `UPDATE character_sheets SET archived_at=NULL,revision=revision+1,updated_at=now()
		WHERE id::text=$1 AND revision=$2 AND archived_at IS NOT NULL RETURNING `+sheetColumns, id, revision))
	if errors.Is(err, pgx.ErrNoRows) {
		return item, ErrConflict
	}
	return updated, err
}
