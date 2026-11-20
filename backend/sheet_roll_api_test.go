package main

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"reflect"
	"strings"
	"testing"
	"time"

	"dnd-os/backend/room"
)

func TestSheetRollAPI(t *testing.T) {
	f := newRollFixture(t)
	ctx := context.Background()
	session := map[string]string{}
	for name, acc := range map[string]Account{"dm": f.dm, "player": f.player, "other": f.other, "outside": f.outside} {
		s, err := f.store.CreateSession(ctx, acc.ID)
		if err != nil {
			t.Fatal(err)
		}
		session[name] = s
	}
	a := &app{store: f.store, hub: room.NewHub(f.store)}
	call := func(handler http.HandlerFunc, id, who, body string) *httptest.ResponseRecorder {
		req := httptest.NewRequest(http.MethodPost, "/api/characters/"+id+"/rolls", strings.NewReader(body))
		if who != "" {
			req.Header.Set("Authorization", "Bearer "+session[who])
		}
		req.SetPathValue("id", id)
		rec := httptest.NewRecorder()
		handler(rec, req)
		return rec
	}
	want := func(rec *httptest.ResponseRecorder, code int, what string) {
		t.Helper()
		if rec.Code != code {
			t.Fatalf("%s: status=%d want %d body=%s", what, rec.Code, code, rec.Body.String())
		}
	}
	state := room.Empty()
	state.Combat = room.Combat{Round: 2, Active: "ally", Entries: []room.Entry{{ID: "ally", Init: 17}, {ID: "hero", Init: 8}}}
	if err := f.store.SaveRoom(ctx, f.campaign.ID, state); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(a.hub.Shutdown)
	s := f.sheet(t, &f.campaign.ID, nil)
	body := func(revision int, extra string) string {
		return fmt.Sprintf(`{"revision":%d,"campaign_id":%q,"selector":"skill/stealth","mode":"","hidden":false,"faces":[12]%s}`, revision, f.campaign.ID, extra)
	}

	// Authorization and catalog.
	want(call(a.sheetRolls, s.ID, "", ""), 401, "GET without login")
	want(call(a.rollSheet, s.ID, "", body(s.Revision, "")), 401, "POST without login")
	want(call(a.sheetRolls, s.ID, "outside", ""), 404, "outsider GET")
	want(call(a.rollSheet, s.ID, "outside", body(s.Revision, "")), 404, "outsider POST")
	want(call(a.sheetRolls, s.ID, "other", ""), 403, "other member GET")
	want(call(a.rollSheet, s.ID, "other", body(s.Revision, "")), 403, "other member POST")
	var catalog SheetRollCatalog
	rec := call(a.sheetRolls, s.ID, "player", "")
	want(rec, 200, "player GET")
	json.Unmarshal(rec.Body.Bytes(), &catalog)
	if catalog.Revision != s.Revision || catalog.CampaignID == nil || *catalog.CampaignID != f.campaign.ID || catalog.PrivateRolls || len(catalog.Actions) == 0 {
		t.Fatalf("player catalog: %+v", catalog)
	}
	rec = call(a.sheetRolls, s.ID, "dm", "")
	want(rec, 200, "DM GET")
	json.Unmarshal(rec.Body.Bytes(), &catalog)
	if !catalog.PrivateRolls {
		t.Fatal("DM catalog has no private rolls")
	}

	// Forged and stale fields.
	want(call(a.rollSheet, s.ID, "player", "null"), 400, "null request")
	want(call(a.rollSheet, s.ID, "player", `{"revision":1,"selector":"initiative","faces":[5]}`), 400, "missing assignment")
	want(call(a.rollSheet, s.ID, "player", body(s.Revision, "")+" {}"), 400, "trailing JSON")
	for _, extra := range []string{`,"expression":"1d20+30"`, `,"modifiers":[{"label":"x","value":30}]`, `,"owner_account_id":"x"`, `,"total":40`} {
		want(call(a.rollSheet, s.ID, "player", body(s.Revision, extra)), 400, "forged "+extra)
	}
	want(call(a.rollSheet, s.ID, "player", `{"revision":`), 400, "malformed body")
	want(call(a.rollSheet, s.ID, "player", strings.Replace(body(s.Revision, ""), "skill/stealth", "skill/nope", 1)), 400, "unknown selector")
	want(call(a.rollSheet, s.ID, "player", body(s.Revision+1, "")), 409, "stale revision")
	want(call(a.rollSheet, s.ID, "player", strings.Replace(body(s.Revision, ""), f.campaign.ID, f.elsewhere.ID, 1)), 409, "wrong campaign")
	hidden := strings.Replace(body(s.Revision, ""), `"hidden":false`, `"hidden":true`, 1)
	want(call(a.rollSheet, s.ID, "player", hidden), 403, "player hidden roll")
	if n := historyCount(t, f.store, f.campaign.ID); n != 0 {
		t.Fatalf("rejected requests stored %d rolls", n)
	}

	// Public replay to the table.
	rm, err := a.hub.Get(ctx, f.campaign.ID)
	if err != nil {
		t.Fatal(err)
	}
	join := func(role room.Role, acc Account) *room.Client {
		c := &room.Client{Role: role, Account: acc.ID, DisplayName: acc.DisplayName, Send: make(chan []byte, 64), Done: make(chan struct{})}
		if !rm.Join(c) {
			t.Fatal("join failed")
		}
		<-c.Send
		return c
	}
	next := func(c *room.Client) (string, room.DiceRoll) {
		t.Helper()
		select {
		case b := <-c.Send:
			var m struct {
				Type string
				Roll room.DiceRoll
			}
			json.Unmarshal(b, &m)
			return m.Type, m.Roll
		case <-time.After(2 * time.Second):
			t.Fatal("no room event")
		}
		return "", room.DiceRoll{}
	}
	dmClient, playerClient := join(room.DM, f.dm), join(room.Player, f.player)
	rec = call(a.rollSheet, s.ID, "player", body(s.Revision, ""))
	want(rec, 200, "player public roll")
	var result SheetRollResult
	json.Unmarshal(rec.Body.Bytes(), &result)
	if result.Roll.ID == "" || result.Roll.RollerName != "Pip" || result.Roll.SheetDetails == nil || result.Roll.SheetDetails.Label != "Stealth" || result.Sheet.Revision != s.Revision {
		t.Fatalf("public result: %+v", result)
	}
	for _, c := range []*room.Client{dmClient, playerClient} {
		if typ, roll := next(c); typ != "dice.roll" || roll.ID != result.Roll.ID || roll.SheetDetails == nil || roll.SheetDetails.Selector != "skill/stealth" {
			t.Fatalf("public event %s %+v", typ, roll)
		}
	}

	// Hidden delivery from the DM.
	rec = call(a.rollSheet, s.ID, "dm", strings.Replace(hidden, "skill/stealth", "initiative", 1))
	want(rec, 200, "DM hidden roll")
	json.Unmarshal(rec.Body.Bytes(), &result)
	if typ, roll := next(dmClient); typ != "dice.roll" || roll.ID != result.Roll.ID || !roll.Hidden {
		t.Fatalf("DM hidden event %s %+v", typ, roll)
	}
	if typ, roll := next(playerClient); typ != "dice.secret" || roll.ID != "" {
		t.Fatalf("player hidden event %s %+v", typ, roll)
	}
	if n := historyCount(t, f.store, f.campaign.ID); n != 2 {
		t.Fatalf("history has %d rolls, want 2", n)
	}

	// Reconnect history keeps the sheet details and hides the DM roll from players.
	for _, c := range []struct {
		role room.Role
		acc  Account
		want int
	}{{room.Player, f.player, 1}, {room.DM, f.dm, 2}} {
		cl := &room.Client{Role: c.role, Account: c.acc.ID, Send: make(chan []byte, 64), Done: make(chan struct{})}
		rm.Join(cl)
		var snap struct {
			Rolls []room.DiceRoll
			State room.State
		}
		json.Unmarshal(<-cl.Send, &snap)
		if !reflect.DeepEqual(snap.State.Combat, state.Combat.For(c.role)) {
			t.Fatalf("initiative changed turn order: %+v", snap.State.Combat)
		}
		if len(snap.Rolls) != c.want || snap.Rolls[0].SheetDetails == nil {
			t.Fatalf("%s snapshot rolls: %+v", c.role, snap.Rolls)
		}
	}

	// A private local roll goes back to the roller only.
	local := f.sheet(t, nil, nil)
	want(call(a.sheetRolls, local.ID, "dm", ""), 404, "DM GET unassigned")
	rec = call(a.rollSheet, local.ID, "player", fmt.Sprintf(`{"revision":%d,"campaign_id":null,"selector":"ability/strength","mode":"adv","hidden":false,"faces":[4,17]}`, local.Revision))
	want(rec, 200, "private local roll")
	json.Unmarshal(rec.Body.Bytes(), &result)
	if result.Roll.ID != "" || result.Roll.SheetDetails == nil || result.Roll.CreatedAt.IsZero() {
		t.Fatalf("local result: %+v", result.Roll)
	}
	want(call(a.rollSheet, local.ID, "player", fmt.Sprintf(`{"revision":%d,"campaign_id":null,"selector":"ability/strength","mode":"","hidden":true,"faces":[4]}`, local.Revision)), 400, "hidden local roll")
	for _, c := range []*room.Client{dmClient, playerClient} {
		select {
		case b := <-c.Send:
			t.Fatalf("local roll sent a room event: %s", b)
		case <-time.After(50 * time.Millisecond):
		}
	}
	if n := historyCount(t, f.store, f.campaign.ID); n != 2 {
		t.Fatalf("local roll changed history to %d", n)
	}

	// The owner loses dice.roll: GET and POST return 403.
	req := httptest.NewRequest(http.MethodPut, "/", strings.NewReader(`{"defaults":{"dice.roll":false}}`))
	req.Header.Set("Authorization", "Bearer "+session["dm"])
	req.SetPathValue("id", f.campaign.ID)
	put := httptest.NewRecorder()
	a.putPermissions(put, req)
	want(put, 200, "DM disables dice.roll")
	want(call(a.sheetRolls, s.ID, "player", ""), 403, "player GET without dice.roll")
	want(call(a.rollSheet, s.ID, "player", body(s.Revision, "")), 403, "player POST without dice.roll")
}
