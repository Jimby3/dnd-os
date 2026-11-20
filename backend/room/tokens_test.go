package room

import (
	"context"
	"encoding/json"
	"strings"
	"testing"
)

func tokenState() State {
	s := Empty()
	s.Map = &Map{URL: "map", Width: 700, Height: 700, Grid: 70, Snap: true}
	for _, t := range []Token{
		{ID: "mine", Name: "Hero", X: 105, Y: 105, Size: 1, OwnerAccountID: "p1", LightRadius: 3},
		{ID: "ally", Name: "Ally", X: 175, Y: 105, Size: 1, OwnerAccountID: "p2"},
		{ID: "orc", Name: "Orc", X: 245, Y: 105, Size: 1},
		{ID: "ghost", Name: "Ghost", X: 105, Y: 175, Size: 1, Hidden: true},
	} {
		s.Tokens[t.ID] = t
	}
	return s
}

func apply(s *State, role Role, account, typ, payload string) (Event, error) {
	return Apply(s, role, account, Message{Type: typ, Payload: json.RawMessage(payload)})
}

func TestTokenLockAndConditionsDefaultsAndValidation(t *testing.T) {
	s := Empty()
	if err := json.Unmarshal([]byte(`{"tokens":{"old":{"id":"old","name":"Old","x":1,"y":2}}}`), &s); err != nil {
		t.Fatal(err)
	}
	if old := s.Tokens["old"]; old.Locked || old.Conditions == nil || len(old.Conditions) != 0 {
		t.Fatalf("legacy token defaults: %+v", old)
	}
	if _, err := apply(&s, DM, "dm", "token.update", `{"id":"old","conditions":["prone","poisoned"],"locked":true}`); err != nil {
		t.Fatal(err)
	}
	if got := s.Tokens["old"]; !got.Locked || strings.Join(got.Conditions, ",") != "prone,poisoned" {
		t.Fatalf("not stored: %+v", got)
	}
	for _, bad := range []string{`{"id":"old","conditions":["sleepy"]}`, `{"id":"old","conditions":["prone","prone"]}`, `{"id":"old","name":"  "}`} {
		if _, err := apply(&s, DM, "dm", "token.update", bad); err == nil {
			t.Fatalf("accepted %s", bad)
		}
	}
	if _, err := apply(&s, DM, "dm", "token.add", `{"id":"n","name":"N","x":1,"y":1,"conditions":["dazed"]}`); err == nil {
		t.Fatal("token.add accepted an unknown condition")
	}
}

func TestLockedTokenRejectsEveryMove(t *testing.T) {
	s := tokenState()
	orc := s.Tokens["orc"]
	orc.Locked = true
	s.Tokens["orc"] = orc
	for _, c := range []struct{ typ, payload string }{
		{"token.move", `{"id":"orc","x":400,"y":400}`},
		{"token.update", `{"id":"orc","x":400}`},
		{"tokens.move", `{"moves":[{"id":"mine","x":400,"y":400},{"id":"orc","x":400,"y":400}]}`},
	} {
		if _, err := apply(&s, DM, "dm", c.typ, c.payload); err == nil || !strings.Contains(err.Error(), "locked") {
			t.Fatalf("%s moved a locked token: %v", c.typ, err)
		}
	}
	if s.Tokens["mine"].X != 105 || s.Tokens["orc"].X != 245 {
		t.Fatal("a rejected batch moved a token")
	}
}

func TestTokensMoveIsAllOrNoneWithOneRevision(t *testing.T) {
	s := tokenState()
	ev, err := apply(&s, DM, "dm", "tokens.move", `{"moves":[{"id":"mine","x":390,"y":390},{"id":"orc","x":460,"y":390}]}`)
	if err != nil || ev.Rev != 1 || s.Rev != 1 {
		t.Fatalf("event=%+v err=%v", ev, err)
	}
	if s.Tokens["mine"].X != 385 || s.Tokens["orc"].X != 455 || !strings.Contains(string(ev.Payload), `"x":385`) {
		t.Fatalf("not snapped: %+v %s", s.Tokens, ev.Payload)
	}
	if _, err := apply(&s, DM, "dm", "tokens.move", `{"moves":[{"id":"mine","x":1,"y":1},{"id":"nope","x":1,"y":1}]}`); err == nil {
		t.Fatal("accepted a missing token")
	}
	if s.Tokens["mine"].X != 385 || s.Rev != 1 {
		t.Fatal("a failed batch changed state")
	}
	for _, bad := range []string{`{"moves":[]}`, `{}`, `{"moves":[{"id":"mine","x":1e999,"y":1}]}`, `{"moves":[` + strings.Repeat(`{"id":"mine","x":1,"y":1},`, maxBatch) + `{"id":"mine","x":1,"y":1}]}`} {
		if _, err := apply(&s, DM, "dm", "tokens.move", bad); err == nil {
			t.Fatalf("accepted %.60s", bad)
		}
	}
}

func TestPlayerTokenRules(t *testing.T) {
	s := tokenState()
	// Owners edit name, size, and conditions only.
	if _, err := apply(&s, Player, "p1", "token.update", `{"id":"mine","name":"Hera","size":2,"conditions":["prone"]}`); err != nil {
		t.Fatal(err)
	}
	if got := s.Tokens["mine"]; got.Name != "Hera" || got.Size != 2 || got.Conditions[0] != "prone" {
		t.Fatalf("owner edit not stored: %+v", got)
	}
	for _, c := range []struct{ typ, payload string }{
		{"token.update", `{"id":"mine","hidden":true}`},
		{"token.update", `{"id":"mine","locked":true}`},
		{"token.update", `{"id":"mine","ownerAccountId":"p2"}`},
		{"token.update", `{"id":"mine","currentHp":1}`},
		{"token.update", `{"id":"mine","visionRadius":99}`},
		{"token.update", `{"id":"ally","name":"Mine now"}`},
		{"token.update", `{"id":"ghost","name":"Boo"}`},
		{"token.remove", `{"id":"orc"}`},
		{"tokens.remove", `{"ids":["mine","ally"]}`},
		{"tokens.duplicate", `{"ids":["orc"]}`},
		{"tokens.update", `{"updates":[{"id":"mine","name":"A"},{"id":"ally","name":"B"}]}`},
		{"token.add", `{"id":"new","name":"New","x":1,"y":1}`},
	} {
		if _, err := apply(&s, Player, "p1", c.typ, c.payload); err == nil {
			t.Fatalf("player sent %s %s", c.typ, c.payload)
		}
	}
	if s.Tokens["ally"].Name != "Ally" || s.Tokens["mine"].Name != "Hera" {
		t.Fatal("a rejected player batch changed state")
	}
	ev, err := apply(&s, Player, "p1", "tokens.duplicate", `{"ids":["mine"]}`)
	if err != nil {
		t.Fatal(err)
	}
	var dup struct {
		Tokens []Token `json:"tokens"`
	}
	_ = json.Unmarshal(ev.Payload, &dup)
	if len(dup.Tokens) != 1 || dup.Tokens[0].OwnerAccountID != "p1" || dup.Tokens[0].Name != "Hera 2" || dup.Tokens[0].ID == "mine" || s.Tokens[dup.Tokens[0].ID].Name != "Hera 2" {
		t.Fatalf("duplicate: %s", ev.Payload)
	}
	if _, err := apply(&s, Player, "p1", "tokens.remove", `{"ids":["`+dup.Tokens[0].ID+`"]}`); err != nil {
		t.Fatal(err)
	}
	// Players move any visible token, never a hidden one.
	if _, err := apply(&s, Player, "p1", "tokens.move", `{"moves":[{"id":"ghost","x":1,"y":1}]}`); err == nil {
		t.Fatal("player moved a hidden token")
	}
}

func TestDuplicateCopiesStatsAndNumbersNames(t *testing.T) {
	s := tokenState()
	ev, err := apply(&s, DM, "dm", "tokens.duplicate", `{"ids":["orc","orc","ghost"]}`)
	if err != nil {
		t.Fatal(err)
	}
	var dup struct {
		Tokens []Token `json:"tokens"`
	}
	_ = json.Unmarshal(ev.Payload, &dup)
	if len(dup.Tokens) != 3 || dup.Tokens[0].Name != "Orc 2" || dup.Tokens[1].Name != "Orc 3" || !dup.Tokens[2].Hidden || dup.Tokens[0].X != 315 || dup.Tokens[0].Y != 175 || len(s.Tokens) != 7 {
		t.Fatalf("duplicate: %s", ev.Payload)
	}
}

func TestTokensRemoveClearsCombatLinks(t *testing.T) {
	s := tokenState()
	s.Combat.Entries = []Entry{{ID: "e", Name: "Orc", TokenID: "orc"}}
	before := s.Combat.Entries
	if _, err := apply(&s, DM, "dm", "tokens.remove", `{"ids":["orc","nope"]}`); err == nil || before[0].TokenID != "orc" || s.Tokens["orc"].ID == "" {
		t.Fatal("a failed remove changed combat or tokens")
	}
	if _, err := apply(&s, DM, "dm", "tokens.remove", `{"ids":["orc","ally"]}`); err != nil || s.Combat.Entries[0].TokenID != "" || len(s.Tokens) != 2 {
		t.Fatalf("remove: %v %+v", err, s.Combat.Entries)
	}
}

func TestTokenEditAndCreateCapabilities(t *testing.T) {
	r := NewWithRolls("campaign", tokenState(), nil, Perms{Defaults: map[string]bool{CapTokenEdit: false, CapTokenCreate: false}}, &memoryStore{})
	go r.Run(context.Background())
	player := &Client{Role: Player, Account: "p1", Send: make(chan []byte, 8), Done: make(chan struct{})}
	if !r.Join(player) {
		t.Fatal("join failed")
	}
	defer r.Leave(player)
	<-player.Send
	for _, c := range []struct{ typ, payload, capability string }{
		{"token.update", `{"id":"mine","name":"X"}`, CapTokenEdit},
		{"tokens.update", `{"updates":[{"id":"mine","name":"X"}]}`, CapTokenEdit},
		{"token.remove", `{"id":"mine"}`, CapTokenCreate},
		{"tokens.remove", `{"ids":["mine"]}`, CapTokenCreate},
		{"tokens.duplicate", `{"ids":["mine"]}`, CapTokenCreate},
	} {
		r.Submit(player, Message{Type: c.typ, Payload: json.RawMessage(c.payload)})
		var got map[string]any
		if err := json.Unmarshal(<-player.Send, &got); err != nil || got["error"] != "permission denied: "+c.capability {
			t.Fatalf("%s: %v", c.typ, got)
		}
	}
	// A player gets a filtered view, not the batch event.
	r.Submit(player, Message{Type: "tokens.move", Payload: json.RawMessage(`{"moves":[{"id":"mine","x":175,"y":175}]}`)})
	var got struct {
		Change struct {
			Type    string         `json:"type"`
			Payload map[string]any `json:"payload"`
		} `json:"change"`
	}
	if err := json.Unmarshal(<-player.Send, &got); err != nil || got.Change.Type != "view.set" || got.Change.Payload["tokens"].(map[string]any)["ghost"] != nil {
		t.Fatalf("player view: %+v", got)
	}
}

func TestTokenLightLimitsAndOwnerRule(t *testing.T) {
	s := tokenState()
	if _, err := apply(&s, DM, "dm", "token.update", `{"id":"orc","lightRadius":61}`); err == nil || err.Error() != "radius too large" {
		t.Fatalf("radius 61: %v", err)
	}
	if _, err := apply(&s, DM, "dm", "token.update", `{"id":"orc","auras":[{"radius":61,"color":"#ffffff"}]}`); err == nil || err.Error() != "radius too large" {
		t.Fatalf("aura radius 61: %v", err)
	}
	five := `[{"radius":1,"color":"#ffffff"},{"radius":1,"color":"#ffffff"},{"radius":1,"color":"#ffffff"},{"radius":1,"color":"#ffffff"},{"radius":1,"color":"#ffffff"}]`
	if _, err := apply(&s, DM, "dm", "token.update", `{"id":"orc","auras":`+five+`}`); err == nil {
		t.Fatal("5 auras accepted")
	}
	if _, err := apply(&s, DM, "dm", "token.update", `{"id":"orc","lightRadius":60}`); err != nil {
		t.Fatal(err)
	}
	// The owner sets light and auras. The owner may not set vision.
	s = tokenState()
	hero := s.Tokens["mine"]
	hero.VisionRadius = 1 // without vision the owner cannot see the token after the light goes off
	s.Tokens["mine"] = hero
	if _, err := apply(&s, Player, "p1", "token.update", `{"id":"mine","lightRadius":0}`); err != nil {
		t.Fatal(err)
	}
	other, _ := s.visibleCells("p2")
	if _, err := apply(&s, Player, "p1", "token.update", `{"id":"mine","lightRadius":4,"auras":[{"radius":2,"color":"#ffcc66"}]}`); err != nil {
		t.Fatal(err)
	}
	lit, _ := s.visibleCells("p2")
	if len(lit) <= len(other) {
		t.Fatalf("a torch did not light cells for another player: %d then %d", len(other), len(lit))
	}
	if _, err := apply(&s, Player, "p1", "token.update", `{"id":"mine","visionRadius":3}`); err == nil {
		t.Fatal("player set vision")
	}
}
