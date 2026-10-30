package main

import (
	"context"
	"strings"
	"time"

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
