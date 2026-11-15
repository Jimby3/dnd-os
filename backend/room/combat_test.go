package room

import (
	"encoding/json"
	"testing"
)

func combatMsg(t *testing.T, s *State, role Role, account, typ, payload string) error {
	t.Helper()
	_, err := Apply(s, role, account, Message{Type: typ, Payload: json.RawMessage(payload)})
	return err
}

func TestCombatOrderPermissionsTurnsAndConditions(t *testing.T) {
	s := Empty()
	for _, p := range []string{`{"id":"a","name":"A","init":12}`, `{"id":"b","name":"B","init":12}`, `{"id":"c","name":"C","init":5}`} {
		if err := combatMsg(t, &s, DM, "dm", "combat.add", p); err != nil {
			t.Fatal(err)
		}
	}
	if s.Combat.Entries[0].ID != "a" || s.Combat.Entries[1].ID != "b" {
		t.Fatalf("tie order: %+v", s.Combat.Entries)
	}
	if err := combatMsg(t, &s, DM, "dm", "combat.move", `{"id":"b","dir":-1}`); err != nil || s.Combat.Entries[0].ID != "b" {
		t.Fatalf("tie move: %v %+v", err, s.Combat.Entries)
	}
	if err := combatMsg(t, &s, DM, "dm", "combat.move", `{"id":"b","dir":1}`); err != nil {
		t.Fatal(err)
	}
	if err := combatMsg(t, &s, DM, "dm", "combat.move", `{"id":"c","dir":-1}`); err == nil {
		t.Fatal("moved across different initiative")
	}
	if err := combatMsg(t, &s, Player, "p1", "combat.update", `{"id":"a","name":"Changed"}`); err == nil {
		t.Fatal("edited another player's entry")
	}
	if err := combatMsg(t, &s, Player, "p1", "combat.add", `{"id":"p","name":"P","init":10}`); err != nil {
		t.Fatal(err)
	}
	if err := combatMsg(t, &s, Player, "p2", "combat.update", `{"id":"p","name":"X"}`); err == nil {
		t.Fatal("edited another account's entry")
	}
	if err := combatMsg(t, &s, DM, "dm", "combat.conditions", `{"id":"a","conditions":[{"label":"Poisoned","rounds":1},{"label":"Blessed","rounds":0}]}`); err != nil {
		t.Fatal(err)
	}
	if err := combatMsg(t, &s, DM, "dm", "combat.turn", `{"action":"start"}`); err != nil {
		t.Fatal(err)
	}
	if err := combatMsg(t, &s, Player, "p1", "combat.turn", `{"action":"next"}`); err == nil {
		t.Fatal("ended another account's turn")
	}
	if err := combatMsg(t, &s, DM, "dm", "combat.turn", `{"action":"next"}`); err != nil {
		t.Fatal(err)
	}
	if len(s.Combat.Entries[0].Conditions) != 1 || s.Combat.Entries[0].Conditions[0].Rounds != 0 {
		t.Fatalf("condition tick: %+v", s.Combat.Entries[0].Conditions)
	}
	if err := combatMsg(t, &s, DM, "dm", "combat.turn", `{"action":"prev"}`); err != nil || len(s.Combat.Entries[0].Conditions) != 1 {
		t.Fatalf("prev changed conditions: %v %+v", err, s.Combat.Entries[0].Conditions)
	}
	for range 4 {
		if err := combatMsg(t, &s, DM, "dm", "combat.turn", `{"action":"next"}`); err != nil {
			t.Fatal(err)
		}
	}
	if s.Combat.Round != 2 {
		t.Fatalf("round wrap: %d", s.Combat.Round)
	}
	if err := combatMsg(t, &s, DM, "dm", "combat.turn", `{"action":"prev"}`); err != nil || s.Combat.Round != 1 || s.Combat.Active != "c" {
		t.Fatalf("previous wrap: %v %+v", err, s.Combat)
	}
	if err := combatMsg(t, &s, DM, "dm", "combat.turn", `{"action":"start"}`); err != nil {
		t.Fatal(err)
	}
	if err := combatMsg(t, &s, DM, "dm", "combat.remove", `{"id":"a"}`); err != nil || s.Combat.Active != "b" {
		t.Fatalf("remove active entry: %v %+v", err, s.Combat)
	}
	if err := combatMsg(t, &s, DM, "dm", "combat.turn", `{"action":"end"}`); err != nil || s.Combat.Active != "" || s.Combat.Round != 0 {
		t.Fatalf("end: %v %+v", err, s.Combat)
	}
}

func TestCombatPermissions(t *testing.T) {
	cases := []struct {
		name                           string
		role                           Role
		account, kind, payload, active string
		allowed                        bool
	}{
		{"dm add", DM, "dm", "combat.add", `{"id":"new","name":"New","init":5}`, "", true},
		{"dm update", DM, "dm", "combat.update", `{"id":"dm1","name":"New"}`, "", true},
		{"dm remove", DM, "dm", "combat.remove", `{"id":"dm1"}`, "", true},
		{"dm move tie", DM, "dm", "combat.move", `{"id":"dm2","dir":-1}`, "", true},
		{"dm conditions", DM, "dm", "combat.conditions", `{"id":"dm1","conditions":[{"label":"Prone","rounds":1}]}`, "", true},
		{"dm next", DM, "dm", "combat.turn", `{"action":"next"}`, "", true},
		{"dm clear", DM, "dm", "combat.clear", `{}`, "", true},
		{"player add", Player, "p1", "combat.add", `{"id":"new","name":"New","init":5,"hidden":true}`, "", true},
		{"player update own", Player, "p1", "combat.update", `{"id":"p","name":"New"}`, "", true},
		{"player remove own", Player, "p1", "combat.remove", `{"id":"p"}`, "", true},
		{"player conditions own", Player, "p1", "combat.conditions", `{"id":"p","conditions":[]}`, "", true},
		{"player end own turn", Player, "p1", "combat.turn", `{"action":"next"}`, "", true},
		{"player update other", Player, "p2", "combat.update", `{"id":"p","name":"New"}`, "", false},
		{"player remove other", Player, "p2", "combat.remove", `{"id":"p"}`, "", false},
		{"player conditions other", Player, "p2", "combat.conditions", `{"id":"p","conditions":[]}`, "", false},
		{"player link token", Player, "p1", "combat.update", `{"id":"p","tokenId":"t"}`, "", false},
		{"player hide entry", Player, "p1", "combat.update", `{"id":"p","hidden":true}`, "", false},
		{"player move", Player, "p1", "combat.move", `{"id":"dm2","dir":-1}`, "", false},
		{"player clear", Player, "p1", "combat.clear", `{}`, "", false},
		{"player start", Player, "p1", "combat.turn", `{"action":"start"}`, "", false},
		{"player previous", Player, "p1", "combat.turn", `{"action":"prev"}`, "", false},
		{"player end combat", Player, "p1", "combat.turn", `{"action":"end"}`, "", false},
		{"player end another turn", Player, "p1", "combat.turn", `{"action":"next"}`, "dm1", false},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			s := Empty()
			s.Tokens["t"] = Token{ID: "t", Name: "T"}
			for _, entry := range []struct{ account, payload string }{{"dm", `{"id":"dm1","name":"D1","init":12}`}, {"dm", `{"id":"dm2","name":"D2","init":12}`}, {"p1", `{"id":"p","name":"P","init":20}`}} {
				role := DM
				if entry.account == "p1" {
					role = Player
				}
				if err := combatMsg(t, &s, role, entry.account, "combat.add", entry.payload); err != nil {
					t.Fatal(err)
				}
			}
			if err := combatMsg(t, &s, DM, "dm", "combat.turn", `{"action":"start"}`); err != nil {
				t.Fatal(err)
			}
			if tc.active != "" {
				s.Combat.Active = tc.active
			}
			err := combatMsg(t, &s, tc.role, tc.account, tc.kind, tc.payload)
			if (err == nil) != tc.allowed {
				t.Fatalf("allowed=%v, error=%v", tc.allowed, err)
			}
			if tc.name == "player add" && s.Combat.Entries[len(s.Combat.Entries)-1].Hidden {
				t.Fatal("player added hidden entry")
			}
		})
	}
}

func TestCombatPlayerViewMasksHiddenAndOldSnapshot(t *testing.T) {
	s := Empty()
	if err := json.Unmarshal([]byte(`{"rev":2,"tokens":{},"fog":[]}`), &s); err != nil {
		t.Fatal(err)
	}
	if err := combatMsg(t, &s, DM, "dm", "combat.add", `{"id":"secret","name":"Secret","init":20,"hidden":true}`); err != nil {
		t.Fatal(err)
	}
	if err := combatMsg(t, &s, DM, "dm", "combat.add", `{"id":"hero","name":"Hero","init":10}`); err != nil {
		t.Fatal(err)
	}
	if err := combatMsg(t, &s, DM, "dm", "combat.turn", `{"action":"start"}`); err != nil {
		t.Fatal(err)
	}
	view := s.For(Player).Combat
	if len(view.Entries) != 1 || view.Entries[0].ID != "hero" || view.Active != "" || !view.Masked {
		t.Fatalf("hidden active leaked: %+v", view)
	}
}

func TestCombatStartRollAndOwner(t *testing.T) {
	s := Empty()
	s.Tokens = map[string]Token{"t1": {ID: "t1", Name: "Ana", OwnerAccountID: "p1"}, "t2": {ID: "t2", Name: "Orc", Hidden: true}}
	if err := combatMsg(t, &s, Player, "p1", "combat.start", `{"entries":[{"id":"x","name":"X"}]}`); err == nil {
		t.Fatal("player started combat")
	}
	if err := combatMsg(t, &s, DM, "dm", "combat.start", `{"entries":[{"id":"a","name":"Ana","tokenId":"t1","mod":3},{"id":"b","name":"Orc","tokenId":"t2","mod":-1},{"id":"c","name":"Bad","tokenId":"nope"}]}`); err == nil || len(s.Combat.Entries) != 0 {
		t.Fatalf("invalid start kept entries: %v %+v", err, s.Combat.Entries)
	}
	if err := combatMsg(t, &s, DM, "dm", "combat.start", `{"entries":[{"id":"a","name":"Ana","tokenId":"t1","mod":3},{"id":"b","name":"Orc","tokenId":"t2","mod":-1},{"id":"c","name":"Bat","mod":20}]}`); err != nil {
		t.Fatal(err)
	}
	c := s.Combat
	if c.Round != 1 || len(c.Entries) != 3 || c.Active != c.Entries[0].ID {
		t.Fatalf("start: %+v", c)
	}
	for i, e := range c.Entries {
		if e.Init < 1+e.Mod || e.Init > 20+e.Mod || (i > 0 && e.Init > c.Entries[i-1].Init) {
			t.Fatalf("roll or order: %+v", c.Entries)
		}
		if e.ID == "a" && e.Owner != "p1" || e.ID == "b" && (!e.Hidden || e.Owner != "dm") {
			t.Fatalf("owner or hidden: %+v", e)
		}
	}
	if err := combatMsg(t, &s, DM, "dm", "combat.add", `{"id":"d","name":"D","init":1,"mod":21}`); err == nil {
		t.Fatal("accepted mod 21")
	}
	if err := combatMsg(t, &s, Player, "p1", "combat.roll", `{"ids":["b"]}`); err == nil {
		t.Fatal("player rolled another entry")
	}
	if err := combatMsg(t, &s, Player, "p1", "combat.roll", `{}`); err != nil {
		t.Fatal(err)
	}
	active := s.Combat.Active
	if err := combatMsg(t, &s, DM, "dm", "combat.roll", `{}`); err != nil || s.Combat.Active != active || s.Combat.Round != 1 {
		t.Fatalf("roll all: %v %+v", err, s.Combat)
	}
	s.Combat.Active = "a"
	if err := combatMsg(t, &s, Player, "p1", "combat.turn", `{"action":"next"}`); err != nil {
		t.Fatalf("token owner could not end turn: %v", err)
	}
	round := s.Combat.Round
	if err := combatMsg(t, &s, DM, "dm", "combat.start", `{"entries":[{"id":"e","name":"Elf"}]}`); err != nil || s.Combat.Round != round || len(s.Combat.Entries) != 4 {
		t.Fatalf("join running combat: %v %+v", err, s.Combat)
	}
}
