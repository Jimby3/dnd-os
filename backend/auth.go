package main

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"errors"
	"fmt"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/jackc/pgx/v5"
	"golang.org/x/crypto/bcrypt"
)

var ErrUnauthorized = errors.New("unauthorized")
var ErrNotFound = errors.New("not found")
var ErrForbidden = errors.New("forbidden")
var ErrCampaignLimit = errors.New("campaign limit reached")
var ErrInvalidName = errors.New("invalid campaign name")

const maxOwnedCampaigns = 10
const maxCampaignName = 80

var ErrAlreadyMember = errors.New("already a campaign member")

func token() (string, []byte, error) {
	b := make([]byte, 32)
	if _, err := rand.Read(b); err != nil {
		return "", nil, err
	}
	return base64.RawURLEncoding.EncodeToString(b), tokenHash(b), nil
}

func tokenHash(b []byte) []byte { sum := sha256.Sum256(b); return sum[:] }

func parseToken(value string) ([]byte, error) {
	b, err := base64.RawURLEncoding.DecodeString(value)
	if err != nil || len(b) != 32 {
		return nil, ErrUnauthorized
	}
	return tokenHash(b), nil
}

func passwordHash(password string) ([]byte, error) {
	if len(password) < 8 || len(password) > 72 {
		return nil, fmt.Errorf("password must be 8 to 72 bytes")
	}
	return bcrypt.GenerateFromPassword([]byte(password), 12)
}

func (s *Store) ResetPassword(ctx context.Context, email, password string) error {
	hash, err := passwordHash(password)
	if err != nil {
		return err
	}
	tx, err := s.pool.Begin(ctx)
	if err != nil {
		return err
	}
	defer tx.Rollback(ctx)
	var accountID string
	err = tx.QueryRow(ctx, `UPDATE accounts SET password_hash=$1 WHERE email=$2 RETURNING id`, string(hash), strings.ToLower(strings.TrimSpace(email))).Scan(&accountID)
	if err != nil {
		return ErrNotFound
	}
	if _, err = tx.Exec(ctx, `DELETE FROM sessions WHERE account_id=$1`, accountID); err != nil {
		return err
	}
	return tx.Commit(ctx)
}

func (s *Store) CheckLogin(ctx context.Context, email, password string) (Account, error) {
	var account Account
	var hash *string
	err := s.pool.QueryRow(ctx, `SELECT id, email, display_name, created_at, password_hash FROM accounts WHERE email=$1`, strings.ToLower(strings.TrimSpace(email))).Scan(&account.ID, &account.Email, &account.DisplayName, &account.CreatedAt, &hash)
	if err != nil || hash == nil || bcrypt.CompareHashAndPassword([]byte(*hash), []byte(password)) != nil {
		return Account{}, ErrUnauthorized
	}
	return account, nil
}

func (s *Store) CreateSession(ctx context.Context, accountID string) (string, error) {
	value, hash, err := token()
	if err != nil {
		return "", err
	}
	_, err = s.pool.Exec(ctx, `INSERT INTO sessions (token_hash, account_id) VALUES ($1,$2)`, hash, accountID)
	return value, err
}

func (s *Store) SessionAccount(ctx context.Context, value string) (Account, error) {
	hash, err := parseToken(value)
	if err != nil {
		return Account{}, err
	}
	var account Account
	err = s.pool.QueryRow(ctx, `SELECT a.id,a.email,a.display_name,a.created_at FROM sessions s JOIN accounts a ON a.id=s.account_id WHERE s.token_hash=$1 AND s.created_at > now() - interval '90 days'`, hash).Scan(&account.ID, &account.Email, &account.DisplayName, &account.CreatedAt)
	if err != nil {
		return Account{}, ErrUnauthorized
	}
	return account, nil
}

func (s *Store) DeleteSession(ctx context.Context, value string) error {
	hash, err := parseToken(value)
	if err != nil {
		return nil
	}
	_, err = s.pool.Exec(ctx, `DELETE FROM sessions WHERE token_hash=$1`, hash)
	return err
}

func (s *Store) DeleteAccountSessions(ctx context.Context, accountID string) error {
	_, err := s.pool.Exec(ctx, `DELETE FROM sessions WHERE account_id=$1`, accountID)
	return err
}

func (s *Store) CreateInvite(ctx context.Context, campaignID, ownerID string, role MembershipRole) (string, error) {
	if role != RoleDM && role != RolePlayer {
		return "", fmt.Errorf("invalid role")
	}
	value, hash, err := token()
	if err != nil {
		return "", err
	}
	tag, err := s.pool.Exec(ctx, `INSERT INTO campaign_invites (token_hash,campaign_id,role,created_by)
		SELECT $1,c.id,$3,$2 FROM campaigns c WHERE c.id=$4 AND c.owner_account_id=$2`, hash, ownerID, string(role), campaignID)
	if err != nil {
		return "", err
	}
	if tag.RowsAffected() == 0 {
		return "", ErrForbidden
	}
	return value, nil
}

type Invite struct {
	CampaignID   string         `json:"campaign_id"`
	CampaignName string         `json:"campaign_name"`
	Role         MembershipRole `json:"role"`
}

func (s *Store) InviteInfo(ctx context.Context, value string) (Invite, error) {
	hash, err := parseToken(value)
	if err != nil {
		return Invite{}, ErrNotFound
	}
	var info Invite
	err = s.pool.QueryRow(ctx, `SELECT i.campaign_id,c.name,i.role FROM campaign_invites i JOIN campaigns c ON c.id=i.campaign_id WHERE i.token_hash=$1 AND i.used_at IS NULL AND i.created_at > now() - interval '30 days'`, hash).Scan(&info.CampaignID, &info.CampaignName, &info.Role)
	if err != nil {
		return Invite{}, ErrNotFound
	}
	return info, nil
}

func (s *Store) AcceptInviteNewAccount(ctx context.Context, value, email, name, password string) (Account, error) {
	hash, err := parseToken(value)
	if err != nil {
		return Account{}, ErrNotFound
	}
	passHash, err := passwordHash(password)
	if err != nil {
		return Account{}, err
	}
	tx, err := s.pool.Begin(ctx)
	if err != nil {
		return Account{}, err
	}
	defer tx.Rollback(ctx)
	var campaignID string
	var role MembershipRole
	err = tx.QueryRow(ctx, `SELECT campaign_id,role FROM campaign_invites WHERE token_hash=$1 AND used_at IS NULL AND created_at > now() - interval '30 days' FOR UPDATE`, hash).Scan(&campaignID, &role)
	if err != nil {
		return Account{}, ErrNotFound
	}
	var account Account
	err = tx.QueryRow(ctx, `INSERT INTO accounts(email,display_name,password_hash) VALUES($1,$2,$3) RETURNING id,email,display_name,created_at`, strings.ToLower(strings.TrimSpace(email)), strings.TrimSpace(name), string(passHash)).Scan(&account.ID, &account.Email, &account.DisplayName, &account.CreatedAt)
	if err != nil {
		return Account{}, err
	}
	if _, err = tx.Exec(ctx, `INSERT INTO campaign_memberships(campaign_id,account_id,role) VALUES($1,$2,$3)`, campaignID, account.ID, string(role)); err != nil {
		return Account{}, err
	}
	if _, err = tx.Exec(ctx, `UPDATE campaign_invites SET used_at=now(),used_by=$2 WHERE token_hash=$1`, hash, account.ID); err != nil {
		return Account{}, err
	}
	return account, tx.Commit(ctx)
}

func (s *Store) AcceptInviteExisting(ctx context.Context, value, accountID string) error {
	hash, err := parseToken(value)
	if err != nil {
		return ErrNotFound
	}
	tx, err := s.pool.Begin(ctx)
	if err != nil {
		return err
	}
	defer tx.Rollback(ctx)
	var campaignID string
	var role MembershipRole
	err = tx.QueryRow(ctx, `SELECT campaign_id,role FROM campaign_invites WHERE token_hash=$1 AND used_at IS NULL AND created_at > now() - interval '30 days' FOR UPDATE`, hash).Scan(&campaignID, &role)
	if err != nil {
		return ErrNotFound
	}
	var exists bool
	if err = tx.QueryRow(ctx, `SELECT EXISTS(SELECT 1 FROM campaign_memberships WHERE campaign_id=$1 AND account_id=$2)`, campaignID, accountID).Scan(&exists); err != nil {
		return err
	}
	if exists {
		return ErrAlreadyMember
	}
	if _, err = tx.Exec(ctx, `INSERT INTO campaign_memberships(campaign_id,account_id,role) VALUES($1,$2,$3)`, campaignID, accountID, string(role)); err != nil {
		return err
	}
	if _, err = tx.Exec(ctx, `UPDATE campaign_invites SET used_at=now(),used_by=$2 WHERE token_hash=$1`, hash, accountID); err != nil {
		return err
	}
	return tx.Commit(ctx)
}

type CampaignMembership struct {
	Campaign      Campaign       `json:"campaign"`
	Role          MembershipRole `json:"role"`
	NextSessionAt *time.Time     `json:"next_session_at"`
}
type CampaignMember struct {
	AccountID   string         `json:"account_id"`
	Email       string         `json:"email,omitempty"`
	DisplayName string         `json:"display_name"`
	Role        MembershipRole `json:"role"`
	LastSeenAt  *time.Time     `json:"last_seen_at"`
	Online      bool           `json:"online"`
}

func (s *Store) ListMyCampaigns(ctx context.Context, accountID string) ([]CampaignMembership, error) {
	rows, err := s.pool.Query(ctx, `
		SELECT c.id,c.name,c.owner_account_id,c.created_at,m.role,
		       (SELECT starts_at FROM game_sessions s
		        WHERE s.campaign_id=c.id AND s.status='scheduled' AND s.starts_at >= now()
		        ORDER BY s.starts_at LIMIT 1)
		FROM campaign_memberships m JOIN campaigns c ON c.id=m.campaign_id
		WHERE m.account_id=$1 ORDER BY c.name`, accountID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	result := []CampaignMembership{}
	for rows.Next() {
		var item CampaignMembership
		if err := rows.Scan(&item.Campaign.ID, &item.Campaign.Name, &item.Campaign.OwnerAccountID, &item.Campaign.CreatedAt, &item.Role, &item.NextSessionAt); err != nil {
			return nil, err
		}
		result = append(result, item)
	}
	return result, rows.Err()
}
func (s *Store) CampaignMembers(ctx context.Context, campaignID, accountID string) ([]CampaignMember, error) {
	var member bool
	if err := s.pool.QueryRow(ctx, `SELECT EXISTS(SELECT 1 FROM campaign_memberships WHERE campaign_id=$1 AND account_id=$2)`, campaignID, accountID).Scan(&member); err != nil {
		return nil, err
	}
	if !member {
		return nil, ErrForbidden
	}
	rows, err := s.pool.Query(ctx, `SELECT a.id,a.email,a.display_name,m.role,m.last_seen_at FROM campaign_memberships m JOIN accounts a ON a.id=m.account_id WHERE m.campaign_id=$1 ORDER BY m.created_at`, campaignID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	result := []CampaignMember{}
	for rows.Next() {
		var item CampaignMember
		if err := rows.Scan(&item.AccountID, &item.Email, &item.DisplayName, &item.Role, &item.LastSeenAt); err != nil {
			return nil, err
		}
		result = append(result, item)
	}
	return result, rows.Err()
}

func (s *Store) CreateOwner(ctx context.Context, email, name, password, campaignName string) (Account, Campaign, error) {
	passHash, err := passwordHash(password)
	if err != nil {
		return Account{}, Campaign{}, err
	}
	tx, err := s.pool.Begin(ctx)
	if err != nil {
		return Account{}, Campaign{}, err
	}
	defer tx.Rollback(ctx)
	var account Account
	err = tx.QueryRow(ctx, `INSERT INTO accounts(email,display_name,password_hash) VALUES($1,$2,$3) RETURNING id,email,display_name,created_at`, strings.ToLower(strings.TrimSpace(email)), strings.TrimSpace(name), string(passHash)).Scan(&account.ID, &account.Email, &account.DisplayName, &account.CreatedAt)
	if err != nil {
		return Account{}, Campaign{}, err
	}
	campaign, err := createOwnedCampaign(ctx, tx, account.ID, campaignName)
	if err != nil {
		return Account{}, Campaign{}, err
	}
	return account, campaign, tx.Commit(ctx)
}

// CreateOwnedCampaign makes a campaign owned by the account, which becomes its DM.
func (s *Store) CreateOwnedCampaign(ctx context.Context, accountID, name string) (Campaign, error) {
	tx, err := s.pool.Begin(ctx)
	if err != nil {
		return Campaign{}, err
	}
	defer tx.Rollback(ctx)
	campaign, err := createOwnedCampaign(ctx, tx, accountID, name)
	if err != nil {
		return Campaign{}, err
	}
	return campaign, tx.Commit(ctx)
}

func createOwnedCampaign(ctx context.Context, tx pgx.Tx, accountID, name string) (Campaign, error) {
	name = strings.TrimSpace(name)
	if name == "" || utf8.RuneCountInString(name) > maxCampaignName {
		return Campaign{}, ErrInvalidName
	}
	// The row lock serializes concurrent creates, so the count below cannot go stale.
	if _, err := tx.Exec(ctx, `SELECT 1 FROM accounts WHERE id=$1 FOR UPDATE`, accountID); err != nil {
		return Campaign{}, err
	}
	var owned int
	if err := tx.QueryRow(ctx, `SELECT count(*) FROM campaigns WHERE owner_account_id=$1`, accountID).Scan(&owned); err != nil {
		return Campaign{}, err
	}
	if owned >= maxOwnedCampaigns {
		return Campaign{}, ErrCampaignLimit
	}
	var campaign Campaign
	err := tx.QueryRow(ctx, `INSERT INTO campaigns(name,owner_account_id) VALUES($1,$2) RETURNING id,name,owner_account_id,created_at`, name, accountID).Scan(&campaign.ID, &campaign.Name, &campaign.OwnerAccountID, &campaign.CreatedAt)
	if err != nil {
		return Campaign{}, err
	}
	_, err = tx.Exec(ctx, `INSERT INTO campaign_memberships(campaign_id,account_id,role) VALUES($1,$2,'dm')`, campaign.ID, accountID)
	return campaign, err
}
