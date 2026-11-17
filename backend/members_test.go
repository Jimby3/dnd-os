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

func TestMemberManagement(t *testing.T) {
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
	owner, campaign, err := store.CreateOwner(ctx, "mm-owner-"+suffix+"@example.invalid", "Owner", "password123", "Members")
	if err != nil {
		t.Fatal(err)
	}
	player, _ := store.CreateAccount(ctx, "mm-player-"+suffix+"@example.invalid", "Player")
	second, _ := store.CreateAccount(ctx, "mm-second-"+suffix+"@example.invalid", "Second")
	outsider, _ := store.CreateAccount(ctx, "mm-out-"+suffix+"@example.invalid", "Outsider")
	for _, id := range []string{player.ID, second.ID} {
		if err := store.AddMembership(ctx, campaign.ID, id, RolePlayer); err != nil {
			t.Fatal(err)
		}
	}
	token := map[string]string{}
	for name, id := range map[string]string{"owner": owner.ID, "player": player.ID, "second": second.ID, "outsider": outsider.ID} {
		if token[name], err = store.CreateSession(ctx, id); err != nil {
			t.Fatal(err)
		}
	}
	var sheetID string
	if err := store.pool.QueryRow(ctx, `INSERT INTO character_sheets(owner_account_id,campaign_id,rules_version,data) VALUES($1,$2,2024,'{}') RETURNING id::text`, player.ID, campaign.ID).Scan(&sheetID); err != nil {
		t.Fatal(err)
	}

	a := &app{store: store, hub: room.NewHub(store)}
	mux := http.NewServeMux()
	mux.HandleFunc("GET /ws", a.ws)
	mux.HandleFunc("GET /api/campaigns/{id}", a.campaign)
	mux.HandleFunc("PATCH /api/campaigns/{id}/members/{account}", a.setMemberRole)
	mux.HandleFunc("DELETE /api/campaigns/{id}/members/{account}", a.removeMember)
	ts := httptest.NewServer(mux)
	defer ts.Close()
	base := ts.URL + "/api/campaigns/" + campaign.ID
	call := func(method, url, who, body string) (int, map[string]any) {
		t.Helper()
		req, _ := http.NewRequest(method, url, strings.NewReader(body))
		req.Header.Set("Authorization", "Bearer "+token[who])
		res, err := http.DefaultClient.Do(req)
		if err != nil {
			t.Fatal(err)
		}
		defer res.Body.Close()
		var out map[string]any
		_ = json.NewDecoder(res.Body).Decode(&out)
		return res.StatusCode, out
	}
	members := func(who string) map[string]map[string]any {
		t.Helper()
		status, out := call("GET", base, who, "")
		if status != 200 {
			t.Fatalf("GET campaign as %s: %d", who, status)
		}
		byName := map[string]map[string]any{}
		for _, m := range out["members"].([]any) {
			m := m.(map[string]any)
			byName[m["display_name"].(string)] = m
		}
		return byName
	}
	dial := func(who string) (*websocket.Conn, map[string]any, error) {
		wsCtx, cancel := context.WithTimeout(ctx, 5*time.Second)
		defer cancel()
		conn, _, err := websocket.Dial(wsCtx, "ws"+strings.TrimPrefix(ts.URL, "http")+"/ws?campaign="+campaign.ID, &websocket.DialOptions{HTTPHeader: http.Header{"Cookie": []string{"session=" + token[who]}}})
		if err != nil {
			return nil, nil, err
		}
		conn.SetReadLimit(1 << 24)
		_, b, err := conn.Read(wsCtx)
		var snap map[string]any
		_ = json.Unmarshal(b, &snap)
		return conn, snap, err
	}
	closeStatus := func(conn *websocket.Conn) (websocket.StatusCode, string) {
		t.Helper()
		wsCtx, cancel := context.WithTimeout(ctx, 5*time.Second)
		defer cancel()
		for {
			if _, _, err := conn.Read(wsCtx); err != nil {
				return websocket.CloseStatus(err), err.Error()
			}
		}
	}

	// Emails: owner sees them, others do not. Nobody has been at the table.
	if m := members("owner")["Player"]; m["email"] == nil || m["last_seen_at"] != nil || m["online"] != false {
		t.Fatalf("owner view of player: %v", m)
	}
	if m := members("player")["Owner"]; m["email"] != nil {
		t.Fatalf("non-owner sees an email: %v", m)
	}

	// last_seen_at is set on join, online is true, and leave sets it again.
	conn, snap, err := dial("player")
	if err != nil || snap["perms"] == nil {
		t.Fatalf("player join: %v %v", err, snap)
	}
	m := members("owner")["Player"]
	if m["online"] != true || m["last_seen_at"] == nil {
		t.Fatalf("player at the table: %v", m)
	}
	joined := m["last_seen_at"]
	conn.Close(websocket.StatusNormalClosure, "")
	deadline := time.Now().Add(3 * time.Second)
	for members("owner")["Player"]["online"] != false || members("owner")["Player"]["last_seen_at"] == joined {
		if time.Now().After(deadline) {
			t.Fatal("leave did not update last_seen_at")
		}
		time.Sleep(50 * time.Millisecond)
	}

	// Only the owner manages members.
	for _, who := range []string{"player", "outsider"} {
		if s, _ := call("PATCH", base+"/members/"+second.ID, who, `{"role":"dm"}`); s != 403 {
			t.Fatalf("%s PATCH: %d", who, s)
		}
		if s, _ := call("DELETE", base+"/members/"+second.ID, who, ""); s != 403 {
			t.Fatalf("%s DELETE: %d", who, s)
		}
	}
	if s, _ := call("PATCH", base+"/members/"+outsider.ID, "owner", `{"role":"dm"}`); s != 404 {
		t.Fatalf("PATCH non-member: %d", s)
	}
	if s, _ := call("DELETE", base+"/members/"+outsider.ID, "owner", ""); s != 404 {
		t.Fatalf("DELETE non-member: %d", s)
	}
	if s, _ := call("PATCH", base+"/members/"+second.ID, "owner", `{"role":"god"}`); s != 400 {
		t.Fatalf("PATCH bad role: %d", s)
	}
	// An unchanged role does not close the member's sockets.
	before := a.hub.Generation(campaign.ID, second.ID)
	if s, _ := call("PATCH", base+"/members/"+second.ID, "owner", `{"role":"player"}`); s != 200 || a.hub.Generation(campaign.ID, second.ID) != before {
		t.Fatalf("unchanged role: %d, generation moved", s)
	}

	// The owner cannot be removed, and the only DM cannot become a player.
	if s, _ := call("DELETE", base+"/members/"+owner.ID, "owner", ""); s != 409 {
		t.Fatalf("DELETE owner: %d", s)
	}
	if s, out := call("PATCH", base+"/members/"+owner.ID, "owner", `{"role":"player"}`); s != 409 || out["error"] != "A campaign needs at least one DM." {
		t.Fatalf("last DM to player: %d %v", s, out)
	}

	// A role change closes the socket with 4001 "role". The reconnect has the new role (DM snapshots carry no perms).
	conn, _, err = dial("player")
	if err != nil {
		t.Fatal(err)
	}
	staleRole := a.hub.Generation(campaign.ID, player.ID)
	if s, _ := call("PATCH", base+"/members/"+player.ID, "owner", `{"role":"dm"}`); s != 200 {
		t.Fatalf("make DM: %d", s)
	}
	if ok, reason := a.hub.Join(campaign.ID, player.ID, staleRole, nil, nil); ok || reason != "role" {
		t.Fatalf("stale role joined: %v %q", ok, reason)
	}
	if code, reason := closeStatus(conn); code != room.CloseRevoked || !strings.Contains(reason, "role") {
		t.Fatalf("role change close: %d %s", code, reason)
	}
	conn, snap, err = dial("player")
	if err != nil || snap["perms"] != nil {
		t.Fatalf("reconnect as DM: %v %v", err, snap)
	}
	conn.Close(websocket.StatusNormalClosure, "")

	// The owner can step down once another DM exists. Then the last DM cannot be removed.
	if s, _ := call("PATCH", base+"/members/"+owner.ID, "owner", `{"role":"player"}`); s != 200 {
		t.Fatalf("owner to player: %d", s)
	}
	if s, out := call("DELETE", base+"/members/"+player.ID, "owner", ""); s != 409 || out["error"] != "A campaign needs at least one DM." {
		t.Fatalf("remove last DM: %d %v", s, out)
	}
	if s, _ := call("PATCH", base+"/members/"+owner.ID, "owner", `{"role":"dm"}`); s != 200 {
		t.Fatalf("owner back to DM: %d", s)
	}

	// Removal closes the live socket with 4001 "removed", blocks reconnect, and unassigns sheets.
	conn, _, err = dial("player")
	if err != nil {
		t.Fatal(err)
	}
	staleMember := a.hub.Generation(campaign.ID, player.ID)
	if s, _ := call("DELETE", base+"/members/"+player.ID, "owner", ""); s != 204 {
		t.Fatalf("remove: %d", s)
	}
	if ok, reason := a.hub.Join(campaign.ID, player.ID, staleMember, nil, nil); ok || reason != "removed" {
		t.Fatalf("removed member joined: %v %q", ok, reason)
	}
	if code, reason := closeStatus(conn); code != room.CloseRevoked || !strings.Contains(reason, "removed") {
		t.Fatalf("removal close: %d %s", code, reason)
	}
	if _, _, err := dial("player"); err == nil || !strings.Contains(err.Error(), "403") {
		t.Fatalf("removed member reconnected: %v", err)
	}
	if s, _ := call("GET", base, "player", ""); s != 403 {
		t.Fatalf("removed member GET campaign: %d", s)
	}
	var campaignID *string
	var revision int
	if err := store.pool.QueryRow(ctx, `SELECT campaign_id::text,revision FROM character_sheets WHERE id=$1`, sheetID).Scan(&campaignID, &revision); err != nil || campaignID != nil || revision != 2 {
		t.Fatalf("sheet after removal: %v %v %v", campaignID, revision, err)
	}
	if _, ok := members("owner")["Player"]; ok {
		t.Fatal("removed member still listed")
	}
}
