package main

import (
	"context"
	"errors"
	"net/http"

	"github.com/jackc/pgx/v5"
)

var (
	ErrLastDM      = errors.New("A campaign needs at least one DM.")
	ErrOwnerMember = errors.New("The owner cannot be removed.")
	ErrInvalidRole = errors.New("role must be dm or player")
)

// lockOwner locks the campaign row, so concurrent member changes cannot both pass the last-DM check.
// It returns ErrForbidden unless actorID owns the campaign.
func lockOwner(ctx context.Context, tx pgx.Tx, campaignID, actorID string) (string, error) {
	var owner string
	err := tx.QueryRow(ctx, `SELECT owner_account_id::text FROM campaigns WHERE id=$1 FOR UPDATE`, campaignID).Scan(&owner)
	if errors.Is(err, pgx.ErrNoRows) {
		return "", ErrNotFound
	}
	if err != nil {
		return "", err
	}
	if owner != actorID {
		return "", ErrForbidden
	}
	return owner, nil
}

// leavesNoDM reports whether the member is the only DM.
func leavesNoDM(ctx context.Context, tx pgx.Tx, campaignID, accountID string) (bool, error) {
	var others int
	err := tx.QueryRow(ctx, `SELECT count(*) FROM campaign_memberships WHERE campaign_id=$1 AND role='dm' AND account_id<>$2`, campaignID, accountID).Scan(&others)
	return others == 0, err
}

// SetMemberRole reports whether the role changed. An unchanged role writes nothing.
func (s *Store) SetMemberRole(ctx context.Context, campaignID, actorID, accountID string, role MembershipRole) (bool, error) {
	if role != RoleDM && role != RolePlayer {
		return false, ErrInvalidRole
	}
	tx, err := s.pool.Begin(ctx)
	if err != nil {
		return false, err
	}
	defer tx.Rollback(ctx)
	if _, err := lockOwner(ctx, tx, campaignID, actorID); err != nil {
		return false, err
	}
	var current MembershipRole
	err = tx.QueryRow(ctx, `SELECT role FROM campaign_memberships WHERE campaign_id=$1 AND account_id=$2`, campaignID, accountID).Scan(&current)
	if errors.Is(err, pgx.ErrNoRows) {
		return false, ErrNotFound
	}
	if err != nil {
		return false, err
	}
	if current == role {
		return false, nil
	}
	if current == RoleDM {
		if last, err := leavesNoDM(ctx, tx, campaignID, accountID); err != nil || last {
			if err == nil {
				err = ErrLastDM
			}
			return false, err
		}
	}
	if _, err := tx.Exec(ctx, `UPDATE campaign_memberships SET role=$3 WHERE campaign_id=$1 AND account_id=$2`, campaignID, accountID, role); err != nil {
		return false, err
	}
	return true, tx.Commit(ctx)
}

// RemoveMember deletes the membership and unassigns the member's sheets from the campaign.
// The sheets stay with their owner. Chat, dice rolls, and tokens stay.
func (s *Store) RemoveMember(ctx context.Context, campaignID, actorID, accountID string) error {
	tx, err := s.pool.Begin(ctx)
	if err != nil {
		return err
	}
	defer tx.Rollback(ctx)
	owner, err := lockOwner(ctx, tx, campaignID, actorID)
	if err != nil {
		return err
	}
	if accountID == owner {
		return ErrOwnerMember
	}
	var current MembershipRole
	err = tx.QueryRow(ctx, `SELECT role FROM campaign_memberships WHERE campaign_id=$1 AND account_id=$2`, campaignID, accountID).Scan(&current)
	if errors.Is(err, pgx.ErrNoRows) {
		return ErrNotFound
	}
	if err != nil {
		return err
	}
	if current == RoleDM {
		if last, err := leavesNoDM(ctx, tx, campaignID, accountID); err != nil || last {
			if err == nil {
				err = ErrLastDM
			}
			return err
		}
	}
	if _, err := tx.Exec(ctx, `DELETE FROM campaign_memberships WHERE campaign_id=$1 AND account_id=$2`, campaignID, accountID); err != nil {
		return err
	}
	if _, err := tx.Exec(ctx, `UPDATE character_sheets SET campaign_id=NULL,revision=revision+1,updated_at=now() WHERE campaign_id=$1 AND owner_account_id=$2`, campaignID, accountID); err != nil {
		return err
	}
	return tx.Commit(ctx)
}

// TouchMember records that the account was at the table now.
func (s *Store) TouchMember(ctx context.Context, campaignID, accountID string) error {
	_, err := s.pool.Exec(ctx, `UPDATE campaign_memberships SET last_seen_at=now() WHERE campaign_id=$1 AND account_id=$2`, campaignID, accountID)
	return err
}

func memberError(w http.ResponseWriter, err error) {
	switch {
	case errors.Is(err, ErrForbidden):
		writeJSON(w, 403, map[string]string{"error": "only the owner can manage members"})
	case errors.Is(err, ErrNotFound):
		writeJSON(w, 404, map[string]string{"error": "member not found"})
	case errors.Is(err, ErrLastDM), errors.Is(err, ErrOwnerMember):
		writeJSON(w, 409, map[string]string{"error": err.Error()})
	case errors.Is(err, ErrInvalidRole):
		writeJSON(w, 400, map[string]string{"error": err.Error()})
	default:
		writeJSON(w, 500, map[string]string{"error": "could not change member"})
	}
}

func (a *app) setMemberRole(w http.ResponseWriter, r *http.Request) {
	u, ok := a.account(w, r)
	if !ok {
		return
	}
	var in struct {
		Role MembershipRole `json:"role"`
	}
	if decode(r, &in) != nil {
		writeJSON(w, 400, map[string]string{"error": "invalid request"})
		return
	}
	campaignID, accountID := r.PathValue("id"), r.PathValue("account")
	changed, err := a.store.SetMemberRole(r.Context(), campaignID, u.ID, accountID, in.Role)
	if err != nil {
		memberError(w, err)
		return
	}
	if changed {
		a.hub.Revoke(campaignID, accountID, "role") // the client reconnects and gets the new role
	}
	writeJSON(w, 200, map[string]string{"role": string(in.Role)})
}

func (a *app) removeMember(w http.ResponseWriter, r *http.Request) {
	u, ok := a.account(w, r)
	if !ok {
		return
	}
	campaignID, accountID := r.PathValue("id"), r.PathValue("account")
	if err := a.store.RemoveMember(r.Context(), campaignID, u.ID, accountID); err != nil {
		memberError(w, err)
		return
	}
	a.hub.Revoke(campaignID, accountID, "removed")
	w.WriteHeader(http.StatusNoContent)
}
