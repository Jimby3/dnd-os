package main

import (
	"context"
	"encoding/json"
	"errors"
	"strings"
	"time"

	"dnd-os/backend/room"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

type Store struct {
	pool *pgxpool.Pool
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
	return state, nil
}

func (s *Store) SaveRoom(ctx context.Context, campaignID string, state room.State) error {
	data, err := json.Marshal(state)
	if err != nil {
		return err
	}
	_, err = s.pool.Exec(ctx, `INSERT INTO room_state(campaign_id,rev,state,updated_at) VALUES($1,$2,$3,now()) ON CONFLICT(campaign_id) DO UPDATE SET rev=EXCLUDED.rev,state=EXCLUDED.state,updated_at=now()`, campaignID, state.Rev, data)
	return err
}

func (s *Store) SaveDiceRoll(ctx context.Context, campaignID string, roll room.DiceRoll) (room.DiceRoll, error) {
	faces := make([]int32, len(roll.Dice))
	for i, face := range roll.Dice {
		faces[i] = int32(face)
	}
	err := s.pool.QueryRow(ctx, `INSERT INTO dice_rolls
		(campaign_id, roller_account_id, roller_name, expression, die_faces, modifier, total)
		VALUES ($1,$2,$3,$4,$5,$6,$7) RETURNING id::text, created_at`,
		campaignID, roll.RollerAccountID, roll.RollerName, roll.Expression, faces, roll.Modifier, roll.Total,
	).Scan(&roll.ID, &roll.CreatedAt)
	return roll, err
}

func (s *Store) LoadRecentDiceRolls(ctx context.Context, campaignID string) ([]room.DiceRoll, error) {
	rows, err := s.pool.Query(ctx, `SELECT id::text, COALESCE(roller_account_id::text,''), roller_name,
		expression, die_faces, modifier, total, created_at FROM dice_rolls
		WHERE campaign_id=$1 ORDER BY created_at DESC, id DESC LIMIT 50`, campaignID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	rolls := make([]room.DiceRoll, 0, 50)
	for rows.Next() {
		var roll room.DiceRoll
		var faces []int32
		if err := rows.Scan(&roll.ID, &roll.RollerAccountID, &roll.RollerName, &roll.Expression, &faces, &roll.Modifier, &roll.Total, &roll.CreatedAt); err != nil {
			return nil, err
		}
		roll.Dice = make([]int, len(faces))
		for i, face := range faces {
			roll.Dice[i] = int(face)
		}
		rolls = append(rolls, roll)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	for i, j := 0, len(rolls)-1; i < j; i, j = i+1, j-1 {
		rolls[i], rolls[j] = rolls[j], rolls[i]
	}
	return rolls, nil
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
