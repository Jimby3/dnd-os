package main

import (
	"context"
	"errors"
	"net/http"
	"regexp"
	"strconv"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgtype"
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

func listGameSessions(ctx context.Context, query func(context.Context, string, ...any) (pgx.Rows, error), campaign, only string, from *time.Time) ([]GameSession, error) {
	rows, err := query(ctx, `
		SELECT s.id::text, s.campaign_id::text, s.title, s.starts_at, s.ends_at, s.notes, s.status,
		       COALESCE(answers.rsvps, '[]'::jsonb)
		FROM game_sessions s
		JOIN campaigns c ON c.id=s.campaign_id
		LEFT JOIN LATERAL (
			SELECT jsonb_agg(jsonb_build_object('account_id', r.account_id,
			       'display_name', a.display_name, 'response', r.response) ORDER BY a.display_name, r.account_id) AS rsvps
			FROM game_session_rsvps r
			JOIN accounts a ON a.id=r.account_id
			WHERE r.game_session_id=s.id AND (
				r.account_id=c.owner_account_id OR EXISTS (
					SELECT 1 FROM campaign_memberships m WHERE m.campaign_id=s.campaign_id AND m.account_id=r.account_id
				)
			)
		) answers ON true
		WHERE s.campaign_id=$1 AND ($2='' OR s.id::text=$2)
		  AND ($3::timestamptz IS NULL OR s.starts_at >= $3)
		ORDER BY s.starts_at, s.id`, campaign, only, from)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	items := []GameSession{}
	for rows.Next() {
		var s GameSession
		if err = rows.Scan(&s.ID, &s.CampaignID, &s.Title, &s.StartsAt, &s.EndsAt, &s.Notes, &s.Status, &s.RSVPs); err != nil {
			return nil, err
		}
		s.StartsAt = s.StartsAt.UTC()
		if s.EndsAt != nil {
			*s.EndsAt = s.EndsAt.UTC()
		}
		items = append(items, s)
	}
	if err = rows.Err(); err != nil {
		return nil, err
	}
	return items, nil
}

func (a *app) saveGameSession(ctx context.Context, campaign, statement string, args ...any) (GameSession, error) {
	var session GameSession
	err := pgx.BeginFunc(ctx, a.store.pool, func(tx pgx.Tx) error {
		// Serialize title numbering within a campaign.
		if _, err := tx.Exec(ctx, `SELECT id FROM campaigns WHERE id=$1 FOR NO KEY UPDATE`, campaign); err != nil {
			return err
		}
		var id string
		if err := tx.QueryRow(ctx, statement, args...).Scan(&id); err != nil {
			return err
		}
		items, err := listGameSessions(ctx, tx.Query, campaign, id, nil)
		if err != nil {
			return err
		}
		if len(items) == 0 {
			return errors.New("written game session is missing")
		}
		session = items[0]
		return nil
	})
	return session, err
}

func (a *app) notifyGameSessionsChanged(campaign string) {
	// The hub keys rooms by the canonical UUID string.
	var id pgtype.UUID
	if err := id.Scan(campaign); err == nil {
		a.hub.Notify(id.String(), "game_sessions.changed")
	}
}

func (a *app) gameSessions(w http.ResponseWriter, r *http.Request) {
	_, role, ok := a.questAccess(w, r)
	if !ok {
		return
	}
	campaign := r.PathValue("id")
	if r.Method == http.MethodGet || r.Method == http.MethodHead {
		var from *time.Time
		if value := r.URL.Query().Get("from"); value != "" {
			start, err := parseGameSessionTime(value)
			if err != nil {
				writeJSON(w, 400, map[string]string{"error": "from must be RFC 3339"})
				return
			}
			from = &start
		}
		items, err := listGameSessions(r.Context(), a.store.pool.Query, campaign, "", from)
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
		Title    *string `json:"title"`
		StartsAt string  `json:"starts_at"`
		EndsAt   *string `json:"ends_at"`
		Notes    string  `json:"notes"`
	}
	if decode(r, &in) != nil {
		writeJSON(w, 400, map[string]string{"error": "invalid game session"})
		return
	}
	var title string
	if in.Title != nil {
		title = strings.TrimSpace(*in.Title)
		if title == "" {
			writeJSON(w, 400, map[string]string{"error": "title is required"})
			return
		}
	}
	starts, err := parseGameSessionTime(in.StartsAt)
	if err != nil {
		writeJSON(w, 400, map[string]string{"error": "starts_at must be RFC 3339"})
		return
	}
	var ends *time.Time
	if in.EndsAt != nil && *in.EndsAt != "" {
		t, err := parseGameSessionTime(*in.EndsAt)
		if err != nil {
			writeJSON(w, 400, map[string]string{"error": "ends_at must be RFC 3339"})
			return
		}
		ends = &t
	}
	session, err := a.saveGameSession(r.Context(), campaign, `
		INSERT INTO game_sessions(campaign_id,title,starts_at,ends_at,notes)
		VALUES($1, COALESCE(NULLIF($2,''), 'Session ' || (
			SELECT number
			FROM generate_series(1, (SELECT count(*) + 1 FROM game_sessions WHERE campaign_id=$1)) AS number
			WHERE NOT EXISTS (
				SELECT 1 FROM game_sessions WHERE campaign_id=$1 AND title='Session ' || number
			)
			ORDER BY number LIMIT 1
		)), $3, $4, $5) RETURNING id::text`, campaign, title, starts, ends, in.Notes)
	if err != nil {
		var pgErr *pgconn.PgError
		if errors.As(err, &pgErr) && (pgErr.Code == "23514" || pgErr.Code == "22021") {
			writeJSON(w, 400, map[string]string{"error": "invalid game session"})
			return
		}
		writeJSON(w, 500, map[string]string{"error": "could not create game session"})
		return
	}
	a.notifyGameSessionsChanged(campaign)
	writeJSON(w, 201, session)
}

var gameSessionTimePattern = regexp.MustCompile(`^\d{4}-\d{2}-\d{2}T\d{2}:\d{2}:\d{2}(\.\d+)?(Z|[+-]([01]\d|2[0-3]):[0-5]\d)$`)

func parseGameSessionTime(value string) (time.Time, error) {
	if !gameSessionTimePattern.MatchString(value) {
		return time.Time{}, errors.New("time must be RFC 3339")
	}
	t, err := time.Parse(time.RFC3339, value)
	if err != nil {
		return time.Time{}, err
	}
	t = t.UTC()
	if t.Year() < 0 || t.Year() > 9999 {
		return time.Time{}, errors.New("time is outside the RFC 3339 range in UTC")
	}
	return t, nil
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
			if _, err := parseGameSessionTime(s); err != nil {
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
			if _, err := parseGameSessionTime(s); err != nil {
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
	campaign := r.PathValue("id")
	var id pgtype.UUID
	if err := id.Scan(r.PathValue("session")); err != nil {
		writeJSON(w, 404, map[string]string{"error": "game session not found"})
		return
	}
	if r.Method == http.MethodDelete {
		tag, err := a.store.pool.Exec(r.Context(), `DELETE FROM game_sessions WHERE id=$1 AND campaign_id=$2`, id, campaign)
		if err != nil {
			writeJSON(w, 500, map[string]string{"error": "could not delete game session"})
			return
		}
		if tag.RowsAffected() == 0 {
			writeJSON(w, 404, map[string]string{"error": "game session not found"})
			return
		}
		a.notifyGameSessionsChanged(campaign)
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
				value, _ = parseGameSessionTime(value.(string))
			}
		}
		args = append(args, value)
		sets = append(sets, key+"=$"+strconv.Itoa(len(args)))
	}
	session, err := a.saveGameSession(r.Context(), campaign, `UPDATE game_sessions SET `+strings.Join(sets, ",")+` WHERE id=$1 AND campaign_id=$2 RETURNING id::text`, args...)
	if err != nil {
		var pgErr *pgconn.PgError
		switch {
		case errors.Is(err, pgx.ErrNoRows):
			writeJSON(w, 404, map[string]string{"error": "game session not found"})
		case errors.As(err, &pgErr) && pgErr.ConstraintName == "game_sessions_end_after_start":
			writeJSON(w, 400, map[string]string{"error": "ends_at must be after starts_at"})
		case pgErr != nil && pgErr.Code == "22021":
			writeJSON(w, 400, map[string]string{"error": "invalid game session fields"})
		default:
			writeJSON(w, 500, map[string]string{"error": "could not update game session"})
		}
		return
	}
	a.notifyGameSessionsChanged(campaign)
	writeJSON(w, 200, session)
}

func (a *app) gameSessionRSVP(w http.ResponseWriter, r *http.Request) {
	u, _, ok := a.questAccess(w, r)
	if !ok {
		return
	}
	campaign := r.PathValue("id")
	var id pgtype.UUID
	if err := id.Scan(r.PathValue("session")); err != nil {
		writeJSON(w, 404, map[string]string{"error": "game session not found"})
		return
	}
	var in struct {
		Response string `json:"response"`
	}
	invalid := r.Method == http.MethodPut && (decode(r, &in) != nil || (in.Response != "yes" && in.Response != "no" && in.Response != "maybe"))
	ctx := r.Context()
	tx, err := a.store.pool.Begin(ctx)
	if err != nil {
		writeJSON(w, 500, map[string]string{"error": "could not change rsvp"})
		return
	}
	defer tx.Rollback(ctx)
	// Keep cancellation and deletion from changing the session before the RSVP commits.
	var status string
	err = tx.QueryRow(ctx, `SELECT status FROM game_sessions WHERE id=$1 AND campaign_id=$2 FOR NO KEY UPDATE`, id, campaign).Scan(&status)
	if errors.Is(err, pgx.ErrNoRows) {
		writeJSON(w, 404, map[string]string{"error": "game session not found"})
		return
	}
	if err != nil {
		writeJSON(w, 500, map[string]string{"error": "could not load game session"})
		return
	}
	if r.Method == http.MethodDelete {
		if _, err := tx.Exec(ctx, `DELETE FROM game_session_rsvps WHERE game_session_id=$1 AND account_id=$2`, id, u.ID); err != nil {
			writeJSON(w, 500, map[string]string{"error": "could not clear rsvp"})
			return
		}
		if err := tx.Commit(ctx); err != nil {
			writeJSON(w, 500, map[string]string{"error": "could not clear rsvp"})
			return
		}
		a.notifyGameSessionsChanged(campaign)
		w.WriteHeader(204)
		return
	}
	if invalid {
		writeJSON(w, 400, map[string]string{"error": "response must be yes, no, or maybe"})
		return
	}
	if status == "cancelled" {
		writeJSON(w, 409, map[string]string{"error": "game session is cancelled"})
		return
	}
	if _, err := tx.Exec(ctx, `INSERT INTO game_session_rsvps(game_session_id,account_id,response) VALUES($1,$2,$3) ON CONFLICT (game_session_id,account_id) DO UPDATE SET response=EXCLUDED.response, updated_at=now()`, id, u.ID, in.Response); err != nil {
		writeJSON(w, 500, map[string]string{"error": "could not save rsvp"})
		return
	}
	if err := tx.Commit(ctx); err != nil {
		writeJSON(w, 500, map[string]string{"error": "could not save rsvp"})
		return
	}
	a.notifyGameSessionsChanged(campaign)
	writeJSON(w, 200, map[string]string{"account_id": u.ID, "response": in.Response})
}
