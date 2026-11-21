package main

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"testing"
	"time"

	"dnd-os/backend/room"
	"github.com/coder/websocket"
)

func TestGameSessionAPI(t *testing.T) {
	if os.Getenv("PGHOST") == "" {
		t.Skip("set PGHOST and related PG* variables to a migrated test database")
	}
	ctx := context.Background()
	store, err := NewStore(ctx)
	if err != nil {
		t.Fatal(err)
	}
	defer store.Close()
	suffix := fmt.Sprint(time.Now().UnixNano())
	dm, campaign, err := store.CreateOwner(ctx, "gs-dm-"+suffix+"@example.invalid", "DM Dana", "password123", "Schedule")
	if err != nil {
		t.Fatal(err)
	}
	player, err := store.CreateAccount(ctx, "gs-player-"+suffix+"@example.invalid", "Player Pat")
	if err != nil {
		t.Fatal(err)
	}
	if err = store.AddMembership(ctx, campaign.ID, player.ID, RolePlayer); err != nil {
		t.Fatal(err)
	}
	outsider, err := store.CreateAccount(ctx, "gs-outsider-"+suffix+"@example.invalid", "Outsider Oz")
	if err != nil {
		t.Fatal(err)
	}
	_, otherCampaign, err := store.CreateOwner(ctx, "gs-other-"+suffix+"@example.invalid", "Other DM", "password123", "Other")
	if err != nil {
		t.Fatal(err)
	}
	tokens := map[string]string{}
	for name, id := range map[string]string{"dm": dm.ID, "player": player.ID, "outsider": outsider.ID} {
		if tokens[name], err = store.CreateSession(ctx, id); err != nil {
			t.Fatal(err)
		}
	}
	a := &app{store: store, hub: room.NewHub(store)}
	defer a.hub.Shutdown()
	mux := http.NewServeMux()
	mux.HandleFunc("GET /ws", a.ws)
	mux.HandleFunc("POST /api/campaigns/{id}/game-sessions", a.gameSessions)
	server := httptest.NewServer(mux)
	defer server.Close()

	// 1. WebSocket gets game_sessions.changed after a DM POST.
	wsURL := "ws" + strings.TrimPrefix(server.URL, "http") + "/ws?campaign=" + campaign.ID
	wsCtx, wsCancel := context.WithTimeout(ctx, 5*time.Second)
	defer wsCancel()
	conn, _, err := websocket.Dial(wsCtx, wsURL, &websocket.DialOptions{HTTPHeader: http.Header{"Cookie": []string{"session=" + tokens["dm"]}}})
	if err != nil {
		t.Fatal(err)
	}
	defer conn.Close(websocket.StatusNormalClosure, "")
	if _, _, err = conn.Read(wsCtx); err != nil {
		t.Fatal(err)
	}
	post, err := http.NewRequest(http.MethodPost, server.URL+"/api/campaigns/"+strings.ToUpper(campaign.ID)+"/game-sessions", strings.NewReader(`{"title":"Notify","starts_at":"2026-12-30T02:00:00Z"}`))
	if err != nil {
		t.Fatal(err)
	}
	post.Header.Set("Authorization", "Bearer "+tokens["dm"])
	post.Header.Set("Content-Type", "application/json")
	posted, err := http.DefaultClient.Do(post)
	if err != nil {
		t.Fatal(err)
	}
	posted.Body.Close()
	if posted.StatusCode != http.StatusCreated {
		t.Fatalf("game session REST write=%d", posted.StatusCode)
	}
	_, event, err := conn.Read(wsCtx)
	if err != nil || string(event) != `{"type":"game_sessions.changed"}` {
		t.Fatalf("game session notification=%s err=%v", event, err)
	}
	if _, err = store.pool.Exec(ctx, `DELETE FROM game_sessions WHERE campaign_id=$1`, campaign.ID); err != nil {
		t.Fatal(err)
	}

	call := func(handler http.HandlerFunc, token, method, body, session string) *httptest.ResponseRecorder {
		req := httptest.NewRequest(method, "/", strings.NewReader(body))
		req.Header.Set("Authorization", "Bearer "+token)
		req.SetPathValue("id", campaign.ID)
		if session != "" {
			req.SetPathValue("session", session)
		}
		rec := httptest.NewRecorder()
		handler(rec, req)
		return rec
	}
	expect := func(rec *httptest.ResponseRecorder, code int, what string) {
		t.Helper()
		if rec.Code != code {
			t.Fatalf("%s=%d want %d: %s", what, rec.Code, code, rec.Body)
		}
	}
	list := func(token string) []GameSession {
		t.Helper()
		rec := call(a.gameSessions, token, http.MethodGet, "", "")
		expect(rec, 200, "list")
		var out struct {
			GameSessions []GameSession `json:"game_sessions"`
		}
		if err := json.Unmarshal(rec.Body.Bytes(), &out); err != nil {
			t.Fatal(err)
		}
		return out.GameSessions
	}
	find := func(items []GameSession, id string) *GameSession {
		for i := range items {
			if items[i].ID == id {
				return &items[i]
			}
		}
		return nil
	}

	expect(call(a.gameSessions, tokens["dm"], http.MethodHead, `{"title":"Read only","starts_at":"2026-12-05T02:00:00Z"}`, ""), 200, "head")

	// 2. DM creates a session.
	rec := call(a.gameSessions, tokens["dm"], http.MethodPost, `{"title":"Session 1","starts_at":"2026-12-05T02:00:00Z","ends_at":"2026-12-05T06:00:00Z","notes":"Bring dice"}`, "")
	expect(rec, 201, "create")
	var s1 GameSession
	if err = json.Unmarshal(rec.Body.Bytes(), &s1); err != nil {
		t.Fatal(err)
	}
	if s1.Status != "scheduled" || s1.RSVPs == nil || len(s1.RSVPs) != 0 {
		t.Fatalf("created session=%+v", s1)
	}

	// 3. Invalid creates.
	for _, body := range []string{
		`{"title":"  ","starts_at":"2026-12-05T02:00:00Z"}`,
		`{"title":"X","starts_at":"tomorrow"}`,
		`{"title":"X","starts_at":"2026-12-05T2:00:00Z"}`,
		`{"title":"X","starts_at":"2026-12-05T02:00:00,1Z"}`,
		`{"title":"X","starts_at":"2026-12-05T02:00:00+24:00"}`,
		`{"title":"X","starts_at":"2026-12-05T02:00:00-01:60"}`,
		`{"title":"X","starts_at":"9999-12-31T23:00:00-02:00"}`,
		`{"title":"X","starts_at":"2026-12-05T02:00:00Z","ends_at":"2026-12-05T01:00:00Z"}`,
	} {
		expect(call(a.gameSessions, tokens["dm"], http.MethodPost, body, ""), 400, "bad create "+body)
	}

	// 4. Access control.
	expect(call(a.gameSessions, tokens["player"], http.MethodPost, `{"title":"X","starts_at":"2026-12-05T02:00:00Z"}`, ""), 403, "player create")
	expect(call(a.gameSessions, tokens["outsider"], http.MethodGet, "", ""), 403, "outsider list")
	expect(call(a.gameSessions, "bad-session", http.MethodGet, "", ""), 401, "bad token list")

	// 5. List is sorted by start time.
	rec = call(a.gameSessions, tokens["dm"], http.MethodPost, `{"title":"Session 0","starts_at":"2026-11-28T02:00:00Z"}`, "")
	expect(rec, 201, "create session 0")
	items := list(tokens["player"])
	if len(items) != 2 || items[0].Title != "Session 0" || items[1].Title != "Session 1" {
		t.Fatalf("list order=%+v", items)
	}

	// 6. Updates.
	rec = call(a.gameSession, tokens["dm"], http.MethodPatch, `{"title":"Session One","notes":"Bring snacks"}`, s1.ID)
	expect(rec, 200, "patch title")
	var patched GameSession
	if err = json.Unmarshal(rec.Body.Bytes(), &patched); err != nil || patched.Title != "Session One" || patched.Notes != "Bring snacks" {
		t.Fatalf("patched=%+v err=%v", patched, err)
	}
	rec = call(a.gameSession, tokens["dm"], http.MethodPatch, `{"ends_at":null}`, s1.ID)
	expect(rec, 200, "patch ends_at null")
	if err = json.Unmarshal(rec.Body.Bytes(), &patched); err != nil || patched.EndsAt != nil {
		t.Fatalf("ends_at not cleared: %+v err=%v", patched, err)
	}
	expect(call(a.gameSession, tokens["dm"], http.MethodPatch, `{"ends_at":"2026-12-01T00:00:00Z"}`, s1.ID), 400, "ends before starts")
	expect(call(a.gameSession, tokens["dm"], http.MethodPatch, `{"color":"red"}`, s1.ID), 400, "unknown field")
	expect(call(a.gameSession, tokens["dm"], http.MethodPatch, `{"status":"done"}`, s1.ID), 400, "bad status")
	expect(call(a.gameSession, tokens["player"], http.MethodPatch, `{"title":"Mine"}`, s1.ID), 403, "player patch")
	expect(call(a.gameSession, tokens["dm"], http.MethodPatch, `{"title":"X"}`, "00000000-0000-4000-8000-000000000000"), 404, "patch unknown")
	var otherID string
	if err = store.pool.QueryRow(ctx, `INSERT INTO game_sessions(campaign_id,title,starts_at) VALUES($1,'Other',now()) RETURNING id::text`, otherCampaign.ID).Scan(&otherID); err != nil {
		t.Fatal(err)
	}
	expect(call(a.gameSession, tokens["dm"], http.MethodPatch, `{"title":"X"}`, otherID), 404, "patch other campaign")

	// 7. RSVPs.
	expect(call(a.gameSessionRSVP, tokens["player"], http.MethodPut, `{"response":"yes"}`, s1.ID), 200, "rsvp yes")
	expect(call(a.gameSessionRSVP, tokens["player"], http.MethodPut, `{"response":"maybe"}`, s1.ID), 200, "rsvp maybe")
	expect(call(a.gameSessionRSVP, tokens["player"], http.MethodPut, `{"response":"sure"}`, s1.ID), 400, "rsvp sure")
	expect(call(a.gameSessionRSVP, tokens["dm"], http.MethodPut, `{"response":"no"}`, s1.ID), 200, "dm rsvp")
	got := find(list(tokens["player"]), s1.ID)
	if got == nil || len(got.RSVPs) != 2 {
		t.Fatalf("rsvps=%+v", got)
	}
	var playerRSVP *GameSessionRSVP
	for i := range got.RSVPs {
		if got.RSVPs[i].AccountID == player.ID {
			playerRSVP = &got.RSVPs[i]
		}
	}
	if playerRSVP == nil || playerRSVP.Response != "maybe" || playerRSVP.DisplayName != "Player Pat" {
		t.Fatalf("player rsvp=%+v", playerRSVP)
	}

	// 8. Clear an RSVP.
	expect(call(a.gameSessionRSVP, tokens["player"], http.MethodDelete, "", s1.ID), 204, "rsvp clear")
	got = find(list(tokens["dm"]), s1.ID)
	if got == nil || len(got.RSVPs) != 1 || got.RSVPs[0].AccountID != dm.ID {
		t.Fatalf("rsvps after clear=%+v", got)
	}

	// 9. RSVPs of non-members stay hidden.
	if _, err = store.pool.Exec(ctx, `INSERT INTO game_session_rsvps(game_session_id,account_id,response) VALUES($1,$2,'yes')`, s1.ID, outsider.ID); err != nil {
		t.Fatal(err)
	}
	if body := call(a.gameSessions, tokens["dm"], http.MethodGet, "", "").Body.String(); strings.Contains(body, "Outsider Oz") {
		t.Fatalf("outsider rsvp listed: %s", body)
	}

	// 10. Cancelled sessions refuse new RSVPs and keep old ones.
	expect(call(a.gameSession, tokens["dm"], http.MethodPatch, `{"status":"cancelled"}`, s1.ID), 200, "cancel")
	expect(call(a.gameSessionRSVP, tokens["player"], http.MethodPut, `{"response":"yes"}`, s1.ID), 409, "rsvp cancelled")
	got = find(list(tokens["dm"]), s1.ID)
	dmKept := false
	if got != nil {
		for _, r := range got.RSVPs {
			dmKept = dmKept || r.AccountID == dm.ID
		}
	}
	if !dmKept {
		t.Fatalf("dm rsvp lost after cancel: %+v", got)
	}
	expect(call(a.gameSessionRSVP, tokens["dm"], http.MethodDelete, "", s1.ID), 204, "clear after cancel")

	t.Run("RSVP waits for cancellation", func(t *testing.T) {
		ctx, cancel := context.WithTimeout(ctx, 5*time.Second)
		defer cancel()
		tx, err := store.pool.Begin(ctx)
		if err != nil {
			t.Fatal(err)
		}
		defer tx.Rollback(ctx)
		if _, err := tx.Exec(ctx, `UPDATE game_sessions SET status='cancelled' WHERE id=$1`, items[0].ID); err != nil {
			t.Fatal(err)
		}
		answer := make(chan *httptest.ResponseRecorder, 1)
		go func() {
			answer <- call(a.gameSessionRSVP, tokens["player"], http.MethodPut, `{"response":"yes"}`, items[0].ID)
		}()
		for {
			var blocked bool
			err := store.pool.QueryRow(ctx, `SELECT EXISTS (SELECT 1 FROM pg_stat_activity WHERE $1::int=ANY(pg_blocking_pids(pid)))`, int32(tx.Conn().PgConn().PID())).Scan(&blocked)
			if err != nil {
				t.Fatal(err)
			}
			if blocked {
				break
			}
			select {
			case rec := <-answer:
				t.Fatalf("RSVP returned %d before cancellation committed", rec.Code)
			case <-time.After(10 * time.Millisecond):
			}
		}
		if err := tx.Commit(ctx); err != nil {
			t.Fatal(err)
		}
		select {
		case rec := <-answer:
			if rec.Code != http.StatusConflict {
				t.Fatalf("RSVP after cancellation returned %d: %s", rec.Code, rec.Body)
			}
		case <-ctx.Done():
			t.Fatal(ctx.Err())
		}
	})

	// 11. RSVP on an unknown session.
	expect(call(a.gameSessionRSVP, tokens["player"], http.MethodDelete, "", "00000000-0000-4000-8000-000000000000"), 404, "rsvp unknown")

	// 12. Delete removes the session and its RSVPs.
	expect(call(a.gameSession, tokens["dm"], http.MethodDelete, "", s1.ID), 204, "delete")
	if find(list(tokens["dm"]), s1.ID) != nil {
		t.Fatal("deleted session still listed")
	}
	var n int
	if err = store.pool.QueryRow(ctx, `SELECT count(*) FROM game_session_rsvps WHERE game_session_id=$1`, s1.ID).Scan(&n); err != nil || n != 0 {
		t.Fatalf("rsvp rows after delete=%d err=%v", n, err)
	}

	now := time.Now().UTC().Truncate(time.Second)
	createAt := func(starts time.Time) GameSession {
		t.Helper()
		rec := call(a.gameSessions, tokens["dm"], http.MethodPost, fmt.Sprintf(`{"starts_at":%q}`, starts.Format(time.RFC3339)), "")
		expect(rec, 201, "create without title")
		var session GameSession
		if err := json.Unmarshal(rec.Body.Bytes(), &session); err != nil {
			t.Fatal(err)
		}
		return session
	}
	past := createAt(now.Add(-time.Hour))
	cancelled := createAt(now.Add(time.Hour))
	next := createAt(now.Add(2 * time.Hour))
	if past.Title != "Session 1" || cancelled.Title != "Session 2" || next.Title != "Session 3" {
		t.Fatalf("default titles: %q, %q, %q", past.Title, cancelled.Title, next.Title)
	}
	expect(call(a.gameSession, tokens["dm"], http.MethodPatch, `{"status":"cancelled"}`, cancelled.ID), 200, "cancel earlier session")
	expect(call(a.gameSession, tokens["dm"], http.MethodPatch, `{"status":"scheduled"}`, cancelled.ID), 200, "restore earlier session")
	expect(call(a.gameSession, tokens["dm"], http.MethodPatch, `{"status":"cancelled"}`, cancelled.ID), 200, "cancel again")

	rec = call(a.campaigns, tokens["player"], http.MethodGet, "", "")
	expect(rec, 200, "campaign list")
	var campaigns []CampaignMembership
	if err := json.Unmarshal(rec.Body.Bytes(), &campaigns); err != nil {
		t.Fatal(err)
	}
	if len(campaigns) != 1 || campaigns[0].NextSessionAt == nil || !campaigns[0].NextSessionAt.Equal(next.StartsAt) {
		t.Fatalf("next session=%+v, want %s", campaigns, next.StartsAt)
	}

	req := httptest.NewRequest(http.MethodGet, "/?from="+next.StartsAt.Format(time.RFC3339), nil)
	req.SetPathValue("id", campaign.ID)
	req.Header.Set("Authorization", "Bearer "+tokens["player"])
	rec = httptest.NewRecorder()
	a.gameSessions(rec, req)
	expect(rec, 200, "filter by start")
	var filtered struct {
		Sessions []GameSession `json:"game_sessions"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &filtered); err != nil {
		t.Fatal(err)
	}
	if find(filtered.Sessions, next.ID) == nil || find(filtered.Sessions, past.ID) != nil || find(filtered.Sessions, cancelled.ID) != nil {
		t.Fatalf("filtered sessions=%+v", filtered.Sessions)
	}
}
