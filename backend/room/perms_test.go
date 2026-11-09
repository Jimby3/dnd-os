package room

import "testing"

func TestPermsAllowedPrecedenceAndEffective(t *testing.T) {
	p := Perms{Defaults: map[string]bool{CapTokenMove: false}, Overrides: map[string]map[string]bool{"player": {CapTokenMove: true, CapDiceRoll: false}}}
	if !p.Allowed("other", CapCombat) || p.Allowed("other", CapTokenMove) || !p.Allowed("player", CapTokenMove) || p.Allowed("player", CapDiceRoll) {
		t.Fatal("permission precedence is incorrect")
	}
	if got := p.Effective("player"); len(got) != len(Known) || !got[CapTokenMove] || got[CapDiceRoll] || !got[CapCombat] {
		t.Fatalf("unexpected effective permissions: %#v", got)
	}
}

func TestPermsValidateRejectsUnknownKeys(t *testing.T) {
	for _, p := range []Perms{{Defaults: map[string]bool{"unknown": true}}, {Overrides: map[string]map[string]bool{"player": {"unknown": false}}}} {
		if p.Validate() == nil {
			t.Fatal("expected unknown capability to fail validation")
		}
	}
}

func TestQuestStatusCapabilityDefaultsToAllowed(t *testing.T) {
	if !Known[CapQuestStatus] || !(Perms{}).Allowed("player", CapQuestStatus) {
		t.Fatal("quest.status must be known and allowed by default")
	}
}
