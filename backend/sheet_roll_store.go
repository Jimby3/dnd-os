package main

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"slices"
	"time"

	"dnd-os/backend/room"
	"github.com/jackc/pgx/v5"
)

// SheetRollRequest is a roll from a saved sheet field. The server resolves the expression and modifiers.
type SheetRollRequest struct {
	Revision   int             `json:"revision"`
	CampaignID *string         `json:"campaign_id"`
	Selector   string          `json:"selector"`
	HitDice    map[int]int     `json:"hit_dice,omitempty"`
	Mode       string          `json:"mode"`
	Hidden     bool            `json:"hidden"`
	Faces      []int           `json:"faces"`
	Throws     json.RawMessage `json:"throws"`
}

// SheetRollState is the sheet revision and health fields after a roll.
type SheetRollState struct {
	Revision           int    `json:"revision"`
	HitPoints          int    `json:"hit_points"`
	HitDice            string `json:"hit_dice"`
	DeathSaveSuccesses int    `json:"death_save_successes"`
	DeathSaveFailures  int    `json:"death_save_failures"`
}

type SheetRollResult struct {
	Roll  room.DiceRoll  `json:"roll"`
	Sheet SheetRollState `json:"sheet"`
}

// SheetRollCatalog is the GET response: the rolls the actor may make from the saved sheet.
type SheetRollCatalog struct {
	Revision     int          `json:"revision"`
	CampaignID   *string      `json:"campaign_id"`
	Actions      []RollAction `json:"actions"`
	PrivateRolls bool         `json:"private_rolls"`
}

// rollAccess checks that the actor may roll from a visible sheet. It reports whether the actor is a campaign DM.
func rollAccess(ctx context.Context, q rowQuerier, item CharacterSheet, actorID string) (bool, error) {
	owner := item.OwnerAccountID == actorID
	if item.ArchivedAt != nil {
		if owner {
			return false, ErrForbidden
		}
		return false, ErrNotFound
	}
	if item.CampaignID == nil {
		if !owner {
			return false, ErrNotFound
		}
		return false, nil
	}
	var role string
	err := q.QueryRow(ctx, `SELECT role FROM campaign_memberships WHERE campaign_id::text=$1 AND account_id::text=$2`, *item.CampaignID, actorID).Scan(&role)
	if errors.Is(err, pgx.ErrNoRows) {
		if owner {
			return false, ErrForbidden
		}
		return false, ErrNotFound
	}
	if err != nil {
		return false, err
	}
	if role == string(RoleDM) {
		return true, nil
	}
	if !owner {
		return false, ErrForbidden
	}
	perms, err := loadPerms(ctx, q, *item.CampaignID)
	if err != nil {
		return false, err
	}
	if !perms.Allowed(actorID, room.CapDiceRoll) {
		return false, ErrForbidden
	}
	return false, nil
}

// SheetRolls returns the saved sheet's roll catalog for an actor who may roll from it.
func (s *Store) SheetRolls(ctx context.Context, id, actorID string) (SheetRollCatalog, error) {
	item, err := s.Sheet(ctx, id, actorID)
	if err != nil {
		return SheetRollCatalog{}, err
	}
	dm, err := rollAccess(ctx, s.pool, item, actorID)
	if err != nil {
		return SheetRollCatalog{}, err
	}
	return SheetRollCatalog{Revision: item.Revision, CampaignID: item.CampaignID, Actions: item.Data.RollCatalog(), PrivateRolls: dm}, nil
}

func sameCampaign(a, b *string) bool {
	return (a == nil) == (b == nil) && (a == nil || *a == *b)
}

// RollSheet resolves, validates, and commits one sheet roll in a transaction.
// An assigned roll goes into campaign history with any health change. An unassigned roll has no campaign record.
func (s *Store) RollSheet(ctx context.Context, actor Account, id string, in SheetRollRequest) (SheetRollResult, error) {
	tx, err := s.pool.Begin(ctx)
	if err != nil {
		return SheetRollResult{}, err
	}
	defer tx.Rollback(ctx)
	item, err := scanSheet(tx.QueryRow(ctx, `SELECT `+sheetColumns+` FROM character_sheets sh WHERE sh.id::text=$1 FOR UPDATE`, id))
	if errors.Is(err, pgx.ErrNoRows) {
		return SheetRollResult{}, ErrNotFound
	}
	if err != nil {
		return SheetRollResult{}, sheetDBError(err)
	}
	dm, err := rollAccess(ctx, tx, item, actor.ID)
	if err != nil {
		return SheetRollResult{}, err
	}
	if in.Revision != item.Revision || !sameCampaign(in.CampaignID, item.CampaignID) {
		return SheetRollResult{}, ErrConflict
	}
	if in.Hidden && (item.CampaignID == nil || !dm) {
		if item.CampaignID == nil {
			return SheetRollResult{}, fmt.Errorf("%w: unassigned rolls are already private", ErrInvalidRoll)
		}
		return SheetRollResult{}, ErrForbidden
	}
	data := item.Data
	action, ok := data.resolveRoll(in.Selector)
	if !ok {
		return SheetRollResult{}, fmt.Errorf("%w: unknown field %q", ErrInvalidRoll, in.Selector)
	}
	if action.Unavailable != "" {
		return SheetRollResult{}, fmt.Errorf("%w: %s", ErrInvalidRoll, action.Unavailable)
	}
	if !slices.Contains(action.Modes, in.Mode) {
		return SheetRollResult{}, fmt.Errorf("%w: %s does not take that mode", ErrInvalidRoll, action.Label)
	}
	if (in.Selector == "hit_dice") != (in.HitDice != nil) {
		return SheetRollResult{}, fmt.Errorf("%w: hit_dice counts go only with the Hit Dice action", ErrInvalidRoll)
	}
	expression := action.Expression
	if in.Selector == "hit_dice" {
		if expression, err = selectHitDice(action.HitDice, in.HitDice); err != nil {
			return SheetRollResult{}, err
		}
	}
	roll, err := room.ValidateRoll(expression, in.Mode, in.Faces, in.Throws)
	if err != nil {
		return SheetRollResult{}, fmt.Errorf("%w: %v", ErrInvalidRoll, err)
	}
	roll.RollerAccountID, roll.RollerName, roll.Hidden = actor.ID, actor.DisplayName, in.Hidden
	details := &room.SheetDetails{SheetID: item.ID, CharacterName: data.Name, Selector: action.Selector, Label: action.Label, Modifiers: action.Modifiers}
	switch in.Selector {
	case "hit_dice":
		details.Health = new(data.spendHitDice(in.HitDice, roll.Dice))
		roll.Total = details.Health.HealingRolled
	case "death_save":
		details.Health = new(data.rollDeathSave(roll.Dice[roll.KeptIndex]))
	}
	roll.SheetDetails = details
	revision := item.Revision
	if details.Health != nil {
		if err = tx.QueryRow(ctx, `UPDATE character_sheets
			SET data = data || jsonb_build_object('hit_points', $2::int, 'hit_dice', $3::text,
				'death_save_successes', $4::int, 'death_save_failures', $5::int),
				revision = revision+1, updated_at = now()
			WHERE id = $1 RETURNING revision`, id, data.HitPoints, data.HitDice,
			data.DeathSaveSuccesses, data.DeathSaveFailures).Scan(&revision); err != nil {
			return SheetRollResult{}, err
		}
	}
	if item.CampaignID != nil {
		if roll, err = insertDiceRoll(ctx, tx, *item.CampaignID, roll); err != nil {
			return SheetRollResult{}, err
		}
	} else {
		roll.CreatedAt = time.Now().UTC()
	}
	if err = tx.Commit(ctx); err != nil {
		return SheetRollResult{}, err
	}
	return SheetRollResult{Roll: roll, Sheet: SheetRollState{Revision: revision, HitPoints: data.HitPoints, HitDice: data.HitDice,
		DeathSaveSuccesses: data.DeathSaveSuccesses, DeathSaveFailures: data.DeathSaveFailures}}, nil
}
