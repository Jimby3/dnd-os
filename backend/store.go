package main

import (
	"context"
	"encoding/json"
	"errors"
	"strings"
	"time"

	"dnd-os/backend/room"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"
)

type Store struct {
	pool *pgxpool.Pool
}

var ErrInvalidPermissionOverride = errors.New("permission override account is not a player in this campaign")
var ErrSceneNotFound = errors.New("scene not found")
var ErrSceneName = errors.New("scene name must contain 1 to 100 characters")
var ErrSceneExists = errors.New("a scene with this name already exists")
var ErrSceneActive = errors.New("the active scene cannot be deleted")

func validSceneName(name string) (string, error) {
	name = strings.TrimSpace(name)
	if name == "" || len([]rune(name)) > 100 {
		return "", ErrSceneName
	}
	return name, nil
}

func sceneError(err error) error {
	if err == nil {
		return nil
	}
	var pgErr *pgconn.PgError
	if errors.As(err, &pgErr) && pgErr.Code == "23505" && pgErr.ConstraintName == "scenes_campaign_id_name_key" {
		return ErrSceneExists
	}
	return err
}

func (s *Store) ListScenes(ctx context.Context, campaignID string) ([]room.Scene, error) {
	rows, err := s.pool.Query(ctx, `SELECT s.id::text,s.name,s.created_at,s.updated_at,COALESCE(s.state->'map'->>'url',''),c.active_scene_id=s.id
		FROM scenes s JOIN campaigns c ON c.id=s.campaign_id WHERE s.campaign_id=$1 ORDER BY s.created_at,s.id`, campaignID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	items := []room.Scene{}
	for rows.Next() {
		var item room.Scene
		var active *bool
		if err := rows.Scan(&item.ID, &item.Name, &item.CreatedAt, &item.UpdatedAt, &item.MapURL, &active); err != nil {
			return nil, err
		}
		item.Active = active != nil && *active
		items = append(items, item)
	}
	return items, rows.Err()
}

func (s *Store) CreateScene(ctx context.Context, campaignID, name string, state room.State) (room.Scene, error) {
	name, err := validSceneName(name)
	if err != nil {
		return room.Scene{}, err
	}
	data, err := json.Marshal(state)
	if err != nil {
		return room.Scene{}, err
	}
	var item room.Scene
	err = s.pool.QueryRow(ctx, `INSERT INTO scenes(campaign_id,name,state) VALUES($1,$2,$3) RETURNING id::text,name,created_at,updated_at`, campaignID, name, data).Scan(&item.ID, &item.Name, &item.CreatedAt, &item.UpdatedAt)
	return item, sceneError(err)
}

func (s *Store) RenameScene(ctx context.Context, campaignID, id, name string) error {
	name, err := validSceneName(name)
	if err != nil {
		return err
	}
	tag, err := s.pool.Exec(ctx, `UPDATE scenes SET name=$3,updated_at=now() WHERE campaign_id=$1 AND id=$2`, campaignID, id, name)
	if err != nil {
		return sceneError(err)
	}
	if tag.RowsAffected() == 0 {
		return ErrSceneNotFound
	}
	return nil
}

func (s *Store) DeleteScene(ctx context.Context, campaignID, id string) error {
	tag, err := s.pool.Exec(ctx, `DELETE FROM scenes s WHERE s.campaign_id=$1 AND s.id=$2
		AND NOT EXISTS (SELECT 1 FROM campaigns c WHERE c.id=s.campaign_id AND c.active_scene_id=s.id)`, campaignID, id)
	if err != nil {
		return err
	}
	if tag.RowsAffected() > 0 {
		return nil
	}
	var exists bool
	if err := s.pool.QueryRow(ctx, `SELECT EXISTS(SELECT 1 FROM scenes WHERE campaign_id=$1 AND id=$2)`, campaignID, id).Scan(&exists); err != nil {
		return err
	}
	if exists {
		return ErrSceneActive
	}
	return ErrSceneNotFound
}

// ActiveScene returns the campaign's active scene id, or "" when none is set.
func (s *Store) ActiveScene(ctx context.Context, campaignID string) (string, error) {
	var id *string
	if err := s.pool.QueryRow(ctx, `SELECT active_scene_id::text FROM campaigns WHERE id=$1`, campaignID).Scan(&id); err != nil {
		return "", err
	}
	if id == nil {
		return "", nil
	}
	return *id, nil
}

func (s *Store) SetActiveScene(ctx context.Context, campaignID, id string) error {
	var arg any
	if id != "" {
		arg = id
	}
	tag, err := s.pool.Exec(ctx, `UPDATE campaigns SET active_scene_id=$2 WHERE id=$1`, campaignID, arg)
	if err != nil {
		return err
	}
	if tag.RowsAffected() == 0 {
		return ErrSceneNotFound
	}
	return nil
}

// SwitchScene saves the outgoing table into scene from, makes scene to active,
// and writes the new live table. All three writes commit in one transaction.
func (s *Store) SwitchScene(ctx context.Context, campaignID, from string, saved room.State, to string, live room.State) error {
	savedData, err := json.Marshal(saved)
	if err != nil {
		return err
	}
	liveData, err := json.Marshal(live)
	if err != nil {
		return err
	}
	return pgx.BeginFunc(ctx, s.pool, func(tx pgx.Tx) error {
		tag, err := tx.Exec(ctx, `UPDATE scenes SET state=$3,updated_at=now() WHERE campaign_id=$1 AND id=$2`, campaignID, from, savedData)
		if err != nil {
			return err
		}
		if tag.RowsAffected() == 0 {
			return ErrSceneNotFound
		}
		tag, err = tx.Exec(ctx, `UPDATE campaigns SET active_scene_id=$2 WHERE id=$1 AND EXISTS (SELECT 1 FROM scenes WHERE campaign_id=$1 AND id=$2)`, campaignID, to)
		if err != nil {
			return err
		}
		if tag.RowsAffected() == 0 {
			return ErrSceneNotFound
		}
		_, err = tx.Exec(ctx, `INSERT INTO room_state(campaign_id,rev,state,updated_at) VALUES($1,$2,$3,now()) ON CONFLICT(campaign_id) DO UPDATE SET rev=EXCLUDED.rev,state=EXCLUDED.state,updated_at=now()`, campaignID, live.Rev, liveData)
		return err
	})
}

func (s *Store) LoadScene(ctx context.Context, campaignID, id string) (room.State, error) {
	var data []byte
	err := s.pool.QueryRow(ctx, `SELECT state FROM scenes WHERE campaign_id=$1 AND id=$2`, campaignID, id).Scan(&data)
	if errors.Is(err, pgx.ErrNoRows) {
		return room.State{}, ErrSceneNotFound
	}
	if err != nil {
		return room.State{}, err
	}
	var state room.State
	if err = json.Unmarshal(data, &state); err != nil {
		return room.State{}, err
	}
	return state, nil
}

type Account struct {
	ID          string    `json:"id"`
	Email       string    `json:"email"`
	DisplayName string    `json:"display_name"`
	CreatedAt   time.Time `json:"created_at"`
}

type Campaign struct {
	ID             string    `json:"id"`
	Name           string    `json:"name"`
	OwnerAccountID string    `json:"owner_account_id"`
	CreatedAt      time.Time `json:"created_at"`
}

type MembershipRole string

const (
	RoleDM     MembershipRole = "dm"
	RolePlayer MembershipRole = "player"
)

func NewStore(ctx context.Context) (*Store, error) {
	pool, err := pgxpool.New(ctx, "")
	if err != nil {
		return nil, err
	}
	if err := pool.Ping(ctx); err != nil {
		pool.Close()
		return nil, err
	}
	return &Store{pool: pool}, nil
}

func (s *Store) Close() {
	s.pool.Close()
}

func (s *Store) CampaignRole(ctx context.Context, campaignID, accountID string) (string, error) {
	var role string
	err := s.pool.QueryRow(ctx, `SELECT COALESCE(m.role, CASE WHEN c.owner_account_id=$2 THEN 'player' END)
		FROM campaigns c LEFT JOIN campaign_memberships m ON m.campaign_id=c.id AND m.account_id=$2
		WHERE c.id=$1 AND (m.account_id IS NOT NULL OR c.owner_account_id=$2)`, campaignID, accountID).Scan(&role)
	if err != nil {
		return "", ErrForbidden
	}
	return role, nil
}

func (s *Store) LoadRoom(ctx context.Context, campaignID string) (room.State, error) {
	state := room.Empty()
	var data []byte
	err := s.pool.QueryRow(ctx, `SELECT state FROM room_state WHERE campaign_id=$1`, campaignID).Scan(&data)
	if errors.Is(err, pgx.ErrNoRows) {
		return state, nil
	}
	if err != nil {
		return room.State{}, err
	}
	if err := json.Unmarshal(data, &state); err != nil {
		return room.State{}, err
	}
	if state.Tokens == nil {
		state.Tokens = map[string]room.Token{}
	}
	if state.Fog == nil {
		state.Fog = []room.Fog{}
	}
	if state.Assets == nil {
		state.Assets = map[string]room.AssetPlacement{}
	}
	return state, nil
}

// ResolveAsset checks that a campaign member may use an asset and returns its image URL, kind, and map walls.
func (s *Store) ResolveAsset(ctx context.Context, campaignID, accountID, assetID string) (string, string, [][4]float64, error) {
	if _, err := s.CampaignRole(ctx, campaignID, accountID); err != nil {
		return "", "", nil, ErrForbidden
	}
	var visibility, owner, home, kind, path string
	var walls [][4]float64
	if err := s.pool.QueryRow(ctx, `SELECT visibility,COALESCE(owner_account_id::text,''),COALESCE(upload_campaign_id::text,''),kind,image_path,walls FROM assets WHERE id=$1 AND deleted_at IS NULL`, assetID).Scan(&visibility, &owner, &home, &kind, &path, &walls); err != nil {
		return "", "", nil, err
	}
	if visibility != "builtin" && owner != accountID && (visibility == "private" || home != campaignID) {
		return "", "", nil, ErrForbidden
	}
	if visibility == "builtin" {
		return path, kind, walls, nil
	}
	return "/api/assets/" + assetID + "/image?campaign=" + campaignID, kind, walls, nil
}

func (s *Store) SaveRoom(ctx context.Context, campaignID string, state room.State) error {
	data, err := json.Marshal(state)
	if err != nil {
		return err
	}
	_, err = s.pool.Exec(ctx, `INSERT INTO room_state(campaign_id,rev,state,updated_at) VALUES($1,$2,$3,now()) ON CONFLICT(campaign_id) DO UPDATE SET rev=EXCLUDED.rev,state=EXCLUDED.state,updated_at=now()`, campaignID, state.Rev, data)
	return err
}

// rowQuerier is a pool or a transaction.
type rowQuerier interface {
	QueryRow(ctx context.Context, sql string, args ...any) pgx.Row
}

func (s *Store) SaveDiceRoll(ctx context.Context, campaignID string, roll room.DiceRoll) (room.DiceRoll, error) {
	return insertDiceRoll(ctx, s.pool, campaignID, roll)
}

func insertDiceRoll(ctx context.Context, q rowQuerier, campaignID string, roll room.DiceRoll) (room.DiceRoll, error) {
	faces := make([]int32, len(roll.Dice))
	for i, face := range roll.Dice {
		faces[i] = int32(face)
	}
	var throws, details any
	if len(roll.Throws) > 0 {
		throws = []byte(roll.Throws)
	}
	if roll.SheetDetails != nil {
		raw, err := json.Marshal(roll.SheetDetails)
		if err != nil {
			return roll, err
		}
		details = raw
	}
	err := q.QueryRow(ctx, `INSERT INTO dice_rolls
		(campaign_id, roller_account_id, roller_name, expression, die_faces, modifier, total, hidden, mode, kept_index, throws, sheet_details)
		VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9,$10,$11,$12) RETURNING id::text, created_at`,
		campaignID, roll.RollerAccountID, roll.RollerName, roll.Expression, faces, roll.Modifier, roll.Total, roll.Hidden, roll.Mode, roll.KeptIndex, throws, details,
	).Scan(&roll.ID, &roll.CreatedAt)
	return roll, err
}

const diceColumns = `id::text, COALESCE(roller_account_id::text,''), roller_name,
		expression, die_faces, modifier, total, hidden, mode, kept_index, throws, sheet_details, created_at`

func scanDiceRolls(rows pgx.Rows) ([]room.DiceRoll, error) {
	defer rows.Close()
	rolls := []room.DiceRoll{}
	for rows.Next() {
		var roll room.DiceRoll
		var faces []int32
		var throws, details []byte
		if err := rows.Scan(&roll.ID, &roll.RollerAccountID, &roll.RollerName, &roll.Expression, &faces, &roll.Modifier, &roll.Total, &roll.Hidden, &roll.Mode, &roll.KeptIndex, &throws, &details, &roll.CreatedAt); err != nil {
			return nil, err
		}
		roll.Throws = throws
		if details != nil {
			roll.SheetDetails = &room.SheetDetails{}
			if err := json.Unmarshal(details, roll.SheetDetails); err != nil {
				return nil, err
			}
		}
		roll.Dice = make([]int, len(faces))
		for i, face := range faces {
			roll.Dice[i] = int(face)
		}
		rolls = append(rolls, roll)
	}
	return rolls, rows.Err()
}

func (s *Store) LoadRecentDiceRolls(ctx context.Context, campaignID string) ([]room.DiceRoll, error) {
	rows, err := s.pool.Query(ctx, `SELECT `+diceColumns+` FROM dice_rolls
		WHERE campaign_id=$1 ORDER BY created_at DESC, id DESC LIMIT 50`, campaignID)
	if err != nil {
		return nil, err
	}
	rolls, err := scanDiceRolls(rows)
	if err != nil {
		return nil, err
	}
	for i, j := 0, len(rolls)-1; i < j; i, j = i+1, j-1 {
		rolls[i], rolls[j] = rolls[j], rolls[i]
	}
	return rolls, nil
}

// LoadDiceHistory returns rolls older than `before`, newest first.
func (s *Store) LoadDiceHistory(ctx context.Context, campaignID, before string, includeHidden bool, limit int) ([]room.DiceRoll, error) {
	rows, err := s.pool.Query(ctx, `SELECT `+diceColumns+` FROM dice_rolls
		WHERE campaign_id=$1 AND ($3 OR NOT hidden)
		AND (created_at, id) < (SELECT created_at, id FROM dice_rolls WHERE id=$2 AND campaign_id=$1)
		ORDER BY created_at DESC, id DESC LIMIT $4`, campaignID, before, includeHidden, limit)
	if err != nil {
		return nil, err
	}
	return scanDiceRolls(rows)
}

func (s *Store) SaveChatMessage(ctx context.Context, campaignID string, message room.ChatMessage) (room.ChatMessage, error) {
	tx, err := s.pool.Begin(ctx)
	if err != nil {
		return room.ChatMessage{}, err
	}
	defer tx.Rollback(ctx)
	if len(message.To) > 0 {
		rows, err := tx.Query(ctx, `SELECT account_id::text FROM campaign_memberships WHERE campaign_id=$1 AND account_id=ANY($2::uuid[]) FOR SHARE`, campaignID, message.To)
		if err != nil {
			return room.ChatMessage{}, err
		}
		members := map[string]bool{}
		for rows.Next() {
			var id string
			if err := rows.Scan(&id); err != nil {
				rows.Close()
				return room.ChatMessage{}, err
			}
			members[id] = true
		}
		if err := rows.Err(); err != nil {
			rows.Close()
			return room.ChatMessage{}, err
		}
		rows.Close()
		if len(members) != len(message.To) {
			return room.ChatMessage{}, errors.New("chat recipient is not a campaign member")
		}
	}
	err = tx.QueryRow(ctx, `INSERT INTO chat_messages (campaign_id,sender_account_id,sender_name,text) VALUES ($1,$2,$3,$4) RETURNING id::text,created_at`, campaignID, message.SenderAccountID, message.SenderName, message.Text).Scan(&message.ID, &message.CreatedAt)
	if err != nil {
		return room.ChatMessage{}, err
	}
	for _, recipient := range message.To {
		if _, err := tx.Exec(ctx, `INSERT INTO chat_recipients(message_id,account_id) VALUES($1,$2)`, message.ID, recipient); err != nil {
			return room.ChatMessage{}, err
		}
	}
	if err := tx.Commit(ctx); err != nil {
		return room.ChatMessage{}, err
	}
	if message.To == nil {
		message.To = []string{}
	}
	return message, nil
}

const chatColumns = `m.id::text,m.sender_account_id::text,m.sender_name,m.text,COALESCE(array_agg(r.account_id::text) FILTER (WHERE r.account_id IS NOT NULL),'{}'),m.created_at`

func scanChatMessages(rows pgx.Rows) ([]room.ChatMessage, error) {
	defer rows.Close()
	messages := []room.ChatMessage{}
	for rows.Next() {
		var message room.ChatMessage
		if err := rows.Scan(&message.ID, &message.SenderAccountID, &message.SenderName, &message.Text, &message.To, &message.CreatedAt); err != nil {
			return nil, err
		}
		if message.To == nil {
			message.To = []string{}
		}
		messages = append(messages, message)
	}
	return messages, rows.Err()
}

func (s *Store) LoadRecentChatMessages(ctx context.Context, campaignID, accountID string, limit int) ([]room.ChatMessage, error) {
	rows, err := s.pool.Query(ctx, `SELECT `+chatColumns+` FROM chat_messages m LEFT JOIN chat_recipients r ON r.message_id=m.id
		WHERE m.campaign_id=$1 AND (cardinality(ARRAY(SELECT account_id FROM chat_recipients WHERE message_id=m.id))=0 OR m.sender_account_id::text=$2 OR EXISTS(SELECT 1 FROM chat_recipients cr WHERE cr.message_id=m.id AND cr.account_id::text=$2))
		GROUP BY m.id ORDER BY m.created_at DESC,m.id DESC LIMIT $3`, campaignID, accountID, limit)
	if err != nil {
		return nil, err
	}
	return scanChatMessages(rows)
}

func (s *Store) LoadChatHistory(ctx context.Context, campaignID, accountID, before string, limit int) ([]room.ChatMessage, error) {
	rows, err := s.pool.Query(ctx, `SELECT `+chatColumns+` FROM chat_messages m LEFT JOIN chat_recipients r ON r.message_id=m.id
		WHERE m.campaign_id=$1 AND (cardinality(ARRAY(SELECT account_id FROM chat_recipients WHERE message_id=m.id))=0 OR m.sender_account_id::text=$2 OR EXISTS(SELECT 1 FROM chat_recipients cr WHERE cr.message_id=m.id AND cr.account_id::text=$2))
		AND (m.created_at,m.id)<(SELECT created_at,id FROM chat_messages WHERE id=$3 AND campaign_id=$1)
		GROUP BY m.id ORDER BY m.created_at DESC,m.id DESC LIMIT $4`, campaignID, accountID, before, limit)
	if err != nil {
		return nil, err
	}
	return scanChatMessages(rows)
}

func (s *Store) LoadPerms(ctx context.Context, campaignID string) (room.Perms, error) {
	return loadPerms(ctx, s.pool, campaignID)
}

func loadPerms(ctx context.Context, q rowQuerier, campaignID string) (room.Perms, error) {
	perms := room.Perms{Defaults: map[string]bool{}, Overrides: map[string]map[string]bool{}}
	var defaults, overrides []byte
	err := q.QueryRow(ctx, `SELECT defaults, overrides FROM campaign_permissions WHERE campaign_id=$1`, campaignID).Scan(&defaults, &overrides)
	if errors.Is(err, pgx.ErrNoRows) {
		return perms, nil
	}
	if err != nil {
		return room.Perms{}, err
	}
	if err := json.Unmarshal(defaults, &perms.Defaults); err != nil {
		return room.Perms{}, err
	}
	if err := json.Unmarshal(overrides, &perms.Overrides); err != nil {
		return room.Perms{}, err
	}
	if perms.Defaults == nil {
		perms.Defaults = map[string]bool{}
	}
	if perms.Overrides == nil {
		perms.Overrides = map[string]map[string]bool{}
	}
	return perms, nil
}

func (s *Store) SavePerms(ctx context.Context, campaignID, actorID string, perms room.Perms) error {
	if err := perms.Validate(); err != nil {
		return err
	}
	if perms.Defaults == nil {
		perms.Defaults = map[string]bool{}
	}
	if perms.Overrides == nil {
		perms.Overrides = map[string]map[string]bool{}
	}
	role, err := s.CampaignRole(ctx, campaignID, actorID)
	if err != nil || role != string(RoleDM) {
		return ErrForbidden
	}
	for accountID := range perms.Overrides {
		var player bool
		if err := s.pool.QueryRow(ctx, `SELECT EXISTS(SELECT 1 FROM campaign_memberships WHERE campaign_id=$1 AND account_id::text=$2 AND role='player')`, campaignID, accountID).Scan(&player); err != nil {
			return err
		}
		if !player {
			return ErrInvalidPermissionOverride
		}
	}
	defaults, err := json.Marshal(perms.Defaults)
	if err != nil {
		return err
	}
	overrides, err := json.Marshal(perms.Overrides)
	if err != nil {
		return err
	}
	_, err = s.pool.Exec(ctx, `INSERT INTO campaign_permissions(campaign_id,defaults,overrides,updated_at) VALUES($1,$2,$3,now()) ON CONFLICT(campaign_id) DO UPDATE SET defaults=EXCLUDED.defaults,overrides=EXCLUDED.overrides,updated_at=now()`, campaignID, defaults, overrides)
	return err
}

func (s *Store) CreateAccount(ctx context.Context, email, displayName string) (Account, error) {
	var account Account
	err := s.pool.QueryRow(ctx,
		`INSERT INTO accounts (email, display_name) VALUES ($1, $2) RETURNING id, email, display_name, created_at`,
		strings.ToLower(strings.TrimSpace(email)), strings.TrimSpace(displayName),
	).Scan(&account.ID, &account.Email, &account.DisplayName, &account.CreatedAt)
	return account, err
}

func (s *Store) CreateCampaign(ctx context.Context, name, ownerAccountID string) (Campaign, error) {
	var campaign Campaign
	err := s.pool.QueryRow(ctx,
		`INSERT INTO campaigns (name, owner_account_id) VALUES ($1, $2) RETURNING id, name, owner_account_id, created_at`,
		strings.TrimSpace(name), ownerAccountID,
	).Scan(&campaign.ID, &campaign.Name, &campaign.OwnerAccountID, &campaign.CreatedAt)
	return campaign, err
}

func (s *Store) AddMembership(ctx context.Context, campaignID, accountID string, role MembershipRole) error {
	_, err := s.pool.Exec(ctx,
		`INSERT INTO campaign_memberships (campaign_id, account_id, role) VALUES ($1, $2, $3)`,
		campaignID, accountID, string(role),
	)
	return err
}
