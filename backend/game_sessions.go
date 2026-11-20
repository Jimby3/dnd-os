package main

import (
	"context"
	"errors"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/jackc/pgx/v5/pgconn"
)

type GameSessionRSVP struct {
	AccountID   string `json:"account_id"`
	DisplayName string `json:"display_name"`
	Response    string `json:"response"`
}
type GameSession struct {
	ID         string            `json:"id"`
	CampaignID string            `json:"campaign_id"`
	Title      string            `json:"title"`
	StartsAt   time.Time         `json:"starts_at"`
	EndsAt     *time.Time        `json:"ends_at"`
	Notes      string            `json:"notes"`
	Status     string            `json:"status"`
	RSVPs      []GameSessionRSVP `json:"rsvps"`
}

// listGameSessions returns every game session of a campaign, or only the one in `only`.
func (a *app) listGameSessions(ctx context.Context, campaign, only string) ([]GameSession, error) {
	rows, err := a.store.pool.Query(ctx, `SELECT id::text,campaign_id::text,title,starts_at,ends_at,notes,status FROM game_sessions WHERE campaign_id=$1 AND ($2='' OR id::text=$2) ORDER BY starts_at,id`, campaign, only)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	items := []GameSession{}
	byID := map[string]int{}
	for rows.Next() {
		var s GameSession
		if err = rows.Scan(&s.ID, &s.CampaignID, &s.Title, &s.StartsAt, &s.EndsAt, &s.Notes, &s.Status); err != nil {
			return nil, err
		}
		s.RSVPs = []GameSessionRSVP{}
		items = append(items, s)
		byID[s.ID] = len(items) - 1
	}
	if err = rows.Err(); err != nil {
		return nil, err
	}
	rsvps, err := a.store.pool.Query(ctx, `SELECT r.game_session_id::text,r.account_id::text,a.display_name,r.response FROM game_session_rsvps r JOIN game_sessions s ON s.id=r.game_session_id JOIN accounts a ON a.id=r.account_id JOIN campaigns c ON c.id=s.campaign_id WHERE s.campaign_id=$1 AND ($2='' OR s.id::text=$2) AND (r.account_id=c.owner_account_id OR EXISTS (SELECT 1 FROM campaign_memberships m WHERE m.campaign_id=s.campaign_id AND m.account_id=r.account_id)) ORDER BY a.display_name,r.account_id`, campaign, only)
	if err != nil {
		return nil, err
	}
	defer rsvps.Close()
	for rsvps.Next() {
		var sid string
		var r GameSessionRSVP
		if err = rsvps.Scan(&sid, &r.AccountID, &r.DisplayName, &r.Response); err != nil {
			return nil, err
		}
		i := byID[sid]
		items[i].RSVPs = append(items[i].RSVPs, r)
	}
	if err = rsvps.Err(); err != nil {
		return nil, err
	}
	return items, nil
}

func (a *app) gameSessions(w http.ResponseWriter, r *http.Request) {
	_, role, ok := a.questAccess(w, r)
	if !ok {
		return
	}
	campaign := r.PathValue("id")
	if r.Method == http.MethodGet {
		items, err := a.listGameSessions(r.Context(), campaign, "")
		if err != nil {
			writeJSON(w, 500, map[string]string{"error": "could not list game sessions"})
			return
		}
		writeJSON(w, 200, map[string]any{"game_sessions": items})
		return
	}
	if role != "dm" {
		writeJSON(w, 403, map[string]string{"error": "DM membership required"})
		return
	}
	var in struct {
		Title    string  `json:"title"`
		StartsAt string  `json:"starts_at"`
		EndsAt   *string `json:"ends_at"`
		Notes    string  `json:"notes"`
	}
	if decode(r, &in) != nil || strings.TrimSpace(in.Title) == "" {
		writeJSON(w, 400, map[string]string{"error": "title is required"})
		return
	}
	starts, err := time.Parse(time.RFC3339, in.StartsAt)
	if err != nil {
		writeJSON(w, 400, map[string]string{"error": "starts_at must be RFC 3339"})
		return
	}
	var ends *time.Time
	if in.EndsAt != nil && *in.EndsAt != "" {
		t, err := time.Parse(time.RFC3339, *in.EndsAt)
		if err != nil {
			writeJSON(w, 400, map[string]string{"error": "ends_at must be RFC 3339"})
			return
		}
		ends = &t
	}
	var id string
	err = a.store.pool.QueryRow(r.Context(), `INSERT INTO game_sessions(campaign_id,title,starts_at,ends_at,notes) VALUES($1,$2,$3,$4,$5) RETURNING id::text`, campaign, strings.TrimSpace(in.Title), starts, ends, in.Notes).Scan(&id)
	if err != nil {
		writeJSON(w, 400, map[string]string{"error": "invalid game session"})
		return
	}
	items, err := a.listGameSessions(r.Context(), campaign, id)
	if err != nil || len(items) == 0 {
		writeJSON(w, 500, map[string]string{"error": "could not load game session"})
		return
	}
	a.hub.Notify(campaign, "game_sessions.changed")
	writeJSON(w, 201, items[0])
}

func validGameSessionFields(fields map[string]any) error {
	for k, v := range fields {
		switch k {
		case "title":
			s, ok := v.(string)
			if !ok || strings.TrimSpace(s) == "" {
				return errors.New("invalid title")
			}
		case "notes":
			if _, ok := v.(string); !ok {
				return errors.New("invalid notes")
			}
		case "status":
			s, ok := v.(string)
			if !ok || (s != "scheduled" && s != "cancelled") {
				return errors.New("invalid status")
			}
		case "starts_at":
			s, ok := v.(string)
			if !ok {
				return errors.New("invalid starts_at")
			}
			if _, err := time.Parse(time.RFC3339, s); err != nil {
				return err
			}
		case "ends_at":
			if v == nil {
				continue
			}
			s, ok := v.(string)
			if !ok {
				return errors.New("invalid ends_at")
			}
			if _, err := time.Parse(time.RFC3339, s); err != nil {
				return err
			}
		default:
			return errors.New("unknown field")
		}
	}
	return nil
}

func (a *app) gameSession(w http.ResponseWriter, r *http.Request) {
	_, role, ok := a.questAccess(w, r)
	if !ok {
		return
	}
	if role != "dm" {
		writeJSON(w, 403, map[string]string{"error": "DM membership required"})
		return
	}
	campaign, id := r.PathValue("id"), r.PathValue("session")
	if r.Method == http.MethodDelete {
		tag, err := a.store.pool.Exec(r.Context(), `DELETE FROM game_sessions WHERE id=$1 AND campaign_id=$2`, id, campaign)
		if err != nil || tag.RowsAffected() == 0 {
			writeJSON(w, 404, map[string]string{"error": "game session not found"})
			return
		}
		a.hub.Notify(campaign, "game_sessions.changed")
		w.WriteHeader(204)
		return
	}
	var fields map[string]any
	if decode(r, &fields) != nil || len(fields) == 0 || validGameSessionFields(fields) != nil {
		writeJSON(w, 400, map[string]string{"error": "invalid game session fields"})
		return
	}
	sets := []string{}
	args := []any{id, campaign}
	for key, value := range fields {
		switch key {
		case "title":
			value = strings.TrimSpace(value.(string))
		case "starts_at", "ends_at":
			if value != nil {
				value, _ = time.Parse(time.RFC3339, value.(string))
			}
		}
		args = append(args, value)
		sets = append(sets, key+"=$"+strconv.Itoa(len(args)))
	}
	var updated string
	err := a.store.pool.QueryRow(r.Context(), `UPDATE game_sessions SET `+strings.Join(sets, ",")+` WHERE id=$1 AND campaign_id=$2 RETURNING id::text`, args...).Scan(&updated)
	if err != nil {
		var pgErr *pgconn.PgError
		if errors.As(err, &pgErr) && pgErr.Code == "23514" {
			writeJSON(w, 400, map[string]string{"error": "ends_at must be after starts_at"})
			return
		}
		writeJSON(w, 404, map[string]string{"error": "game session not found"})
		return
	}
	items, err := a.listGameSessions(r.Context(), campaign, id)
	if err != nil || len(items) == 0 {
		writeJSON(w, 500, map[string]string{"error": "could not load game session"})
		return
	}
	a.hub.Notify(campaign, "game_sessions.changed")
	writeJSON(w, 200, items[0])
}

func (a *app) gameSessionRSVP(w http.ResponseWriter, r *http.Request) {
	u, _, ok := a.questAccess(w, r)
	if !ok {
		return
	}
	campaign, id := r.PathValue("id"), r.PathValue("session")
	var status string
	if err := a.store.pool.QueryRow(r.Context(), `SELECT status FROM game_sessions WHERE id=$1 AND campaign_id=$2`, id, campaign).Scan(&status); err != nil {
		writeJSON(w, 404, map[string]string{"error": "game session not found"})
		return
	}
	if r.Method == http.MethodDelete {
		if _, err := a.store.pool.Exec(r.Context(), `DELETE FROM game_session_rsvps WHERE game_session_id=$1 AND account_id=$2`, id, u.ID); err != nil {
			writeJSON(w, 500, map[string]string{"error": "could not clear rsvp"})
			return
		}
		a.hub.Notify(campaign, "game_sessions.changed")
		w.WriteHeader(204)
		return
	}
	var in struct {
		Response string `json:"response"`
	}
	if decode(r, &in) != nil || (in.Response != "yes" && in.Response != "no" && in.Response != "maybe") {
		writeJSON(w, 400, map[string]string{"error": "response must be yes, no, or maybe"})
		return
	}
	if status == "cancelled" {
		writeJSON(w, 409, map[string]string{"error": "game session is cancelled"})
		return
	}
	if _, err := a.store.pool.Exec(r.Context(), `INSERT INTO game_session_rsvps(game_session_id,account_id,response) VALUES($1,$2,$3) ON CONFLICT (game_session_id,account_id) DO UPDATE SET response=EXCLUDED.response, updated_at=now()`, id, u.ID, in.Response); err != nil {
		writeJSON(w, 500, map[string]string{"error": "could not save rsvp"})
		return
	}
	a.hub.Notify(campaign, "game_sessions.changed")
	writeJSON(w, 200, map[string]string{"account_id": u.ID, "response": in.Response})
}
