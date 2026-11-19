package main

import (
	"context"
	"errors"
	"fmt"
	"os"
	"reflect"
	"testing"
	"time"

	"dnd-os/backend/room"
)

func catalogMap(d SheetData) map[string]RollAction {
	out := map[string]RollAction{}
	for _, a := range d.RollCatalog() {
		if _, dup := out[a.Selector]; dup {
			panic("duplicate selector " + a.Selector)
		}
		out[a.Selector] = a
	}
	return out
}

func TestSheetRollCatalogSelectors(t *testing.T) {
	d := testSheet() // level 5: proficiency 3. STR 9, DEX 16, CON 12, INT 10, WIS 14, CHA 8.
	d.SkillProficiencies = map[string]int{"stealth": 2, "perception": 1}
	d.Spells = []SheetEntry{{Name: "Fire Bolt", Dice: "2d10", Modifier: 6}, {Name: "Cure Wounds", Dice: "1d8+3"}}
	d.Equipment = []SheetEntry{{Name: "Potion", Dice: "2d4+2"}, {Name: "Rope"}}
	d.Features = []SheetEntry{{Name: "Second Wind", Dice: "1d10+5"}}
	d.Proficiencies = []SheetEntry{{Name: "Dice set", Dice: "1d6"}}
	d.Resources = []SheetEntry{{Name: "Bardic Inspiration", Dice: "1d8"}}
	c := catalogMap(d)
	want := map[string]struct {
		expr  string
		mods  []room.SheetModifier
		modes []string
	}{
		"ability/strength":     {"1d20-1", []room.SheetModifier{{Label: "Strength", Value: -1}}, d20Modes},
		"ability/dexterity":    {"1d20+3", []room.SheetModifier{{Label: "Dexterity", Value: 3}}, d20Modes},
		"ability/constitution": {"1d20+1", []room.SheetModifier{{Label: "Constitution", Value: 1}}, d20Modes},
		"ability/wisdom":       {"1d20+2", []room.SheetModifier{{Label: "Wisdom", Value: 2}}, d20Modes},
		"ability/intelligence": {"1d20", []room.SheetModifier{{Label: "Intelligence", Value: 0}}, d20Modes},
		"ability/charisma":     {"1d20-1", []room.SheetModifier{{Label: "Charisma", Value: -1}}, d20Modes},
		"save/dexterity":       {"1d20+6", []room.SheetModifier{{Label: "Dexterity", Value: 3}, {Label: "Proficiency", Value: 3}}, d20Modes},
		"save/wisdom":          {"1d20+2", []room.SheetModifier{{Label: "Wisdom", Value: 2}}, d20Modes},
		"skill/stealth":        {"1d20+9", []room.SheetModifier{{Label: "Dexterity", Value: 3}, {Label: "Expertise", Value: 6}}, d20Modes},
		"skill/perception":     {"1d20+5", []room.SheetModifier{{Label: "Wisdom", Value: 2}, {Label: "Proficiency", Value: 3}}, d20Modes},
		"skill/athletics":      {"1d20-1", []room.SheetModifier{{Label: "Strength", Value: -1}}, d20Modes},
		"initiative":           {"1d20+3", []room.SheetModifier{{Label: "Dexterity", Value: 3}}, d20Modes},
		"attacks/0/attack":     {"1d20", []room.SheetModifier{{Label: "Attack bonus", Value: 0}}, d20Modes},
		"attacks/0/dice":       {"1d8+3", []room.SheetModifier{{Label: "Bonus", Value: 3}}, normalModes},
		"spells/0/attack":      {"1d20+6", []room.SheetModifier{{Label: "Attack bonus", Value: 6}}, d20Modes},
		"spells/0/dice":        {"2d10", []room.SheetModifier{}, normalModes},
		"spells/1/dice":        {"1d8+3", []room.SheetModifier{{Label: "Bonus", Value: 3}}, normalModes},
		"equipment/0/dice":     {"2d4+2", []room.SheetModifier{{Label: "Bonus", Value: 2}}, normalModes},
		"features/0/dice":      {"1d10+5", []room.SheetModifier{{Label: "Bonus", Value: 5}}, normalModes},
		"proficiencies/0/dice": {"1d6", []room.SheetModifier{}, normalModes},
		"resources/0/dice":     {"1d8", []room.SheetModifier{}, normalModes},
		"death_save":           {"1d20", []room.SheetModifier{}, d20Modes},
	}
	for sel, w := range want {
		a, ok := c[sel]
		if !ok {
			t.Errorf("%s missing", sel)
			continue
		}
		if a.Expression != w.expr || !reflect.DeepEqual(a.Modifiers, w.mods) || !reflect.DeepEqual(a.Modes, w.modes) {
			t.Errorf("%s = %+v", sel, a)
		}
	}
	for _, missing := range []string{"spells/1/attack", "equipment/1/dice"} {
		if _, ok := c[missing]; ok {
			t.Errorf("%s offered", missing)
		}
	}
	count := map[string]int{}
	for sel := range c {
		for _, prefix := range []string{"ability/", "save/", "skill/"} {
			if len(sel) > len(prefix) && sel[:len(prefix)] == prefix {
				count[prefix]++
			}
		}
	}
	if count["ability/"] != 6 || count["save/"] != 6 || count["skill/"] != 18 {
		t.Fatalf("counts %v", count)
	}
	if c["skill/sleight_of_hand"].Label != "Sleight of Hand" || c["attacks/0/dice"].Label != "Sword damage" {
		t.Fatalf("labels %q %q", c["skill/sleight_of_hand"].Label, c["attacks/0/dice"].Label)
	}
	// Every skill uses its governing ability.
	m := d.Modifiers()
	for skill, a := range skillAbility {
		total := 0
		for _, mod := range c["skill/"+skill].Modifiers {
			total += mod.Value
		}
		if total != m.Skills[skill] || c["skill/"+skill].Modifiers[0].Label != titleWords(a) {
			t.Errorf("skill %s total %d want %d", skill, total, m.Skills[skill])
		}
	}
}

func TestSheetRollCatalogEdgeCases(t *testing.T) {
	d := testSheet()
	d.SkillProficiencies = nil
	d.SaveProficiencies = nil
	d.Abilities["strength"] = 1
	d.Abilities["charisma"] = 7
	d.InitiativeBonus = -2
	d.Attacks = []SheetEntry{{Name: "Dagger", Dice: "1d4", Modifier: 4}, {Name: "Dagger", Dice: "1d4+2", Modifier: 4}}
	c := catalogMap(d)
	if a := c["ability/strength"]; a.Expression != "1d20-5" {
		t.Fatalf("strength 1: %+v", a)
	}
	if a := c["skill/persuasion"]; a.Expression != "1d20-2" || len(a.Modifiers) != 1 {
		t.Fatalf("missing rank: %+v", a)
	}
	if a := c["save/dexterity"]; len(a.Modifiers) != 1 {
		t.Fatalf("missing save proficiency: %+v", a)
	}
	if a := c["initiative"]; a.Expression != "1d20-2" || a.Modifiers[0].Label != "Initiative bonus" {
		t.Fatalf("initiative bonus: %+v", a)
	}
	if c["attacks/0/dice"].Expression != "1d4" || c["attacks/1/dice"].Expression != "1d4+2" || c["attacks/1/attack"].Label != "Dagger attack" {
		t.Fatal("duplicate entry names did not keep separate selectors")
	}
}

func TestSheetRollLimits(t *testing.T) {
	d := testSheet()
	for _, ok := range []string{"20d6", "1d100+100", "1d4-100", "2d20"} {
		d.Attacks = []SheetEntry{{Name: "Edge", Dice: ok}}
		if err := d.CheckDiceLimits(nil); err != nil {
			t.Errorf("%s rejected: %v", ok, err)
		}
	}
	for _, bad := range []string{"0d6", "21d6", "1d6+101", "1d6-101"} {
		d.Attacks = []SheetEntry{{Name: "Edge", Dice: bad}}
		if err := d.Validate(); err != nil {
			t.Fatalf("%s fails entry syntax, so the test proves nothing: %v", bad, err)
		}
		if err := d.CheckDiceLimits(nil); err == nil {
			t.Errorf("new %s accepted", bad)
		}
	}
	// Legacy formulas survive unrelated edits, up to their previous count per list.
	old := testSheet()
	old.Attacks = []SheetEntry{{Name: "Old", Dice: "21d6"}, {Name: "Older", Dice: "0d6"}}
	edit := old
	edit.Name = "Renamed"
	edit.Attacks = []SheetEntry{{Name: "Renamed old", Dice: "21d6"}, {Name: "Older", Dice: "0d6"}, {Name: "New", Dice: "1d6"}}
	if err := edit.CheckDiceLimits(&old); err != nil {
		t.Fatalf("legacy formula rejected: %v", err)
	}
	edit.Attacks = append(edit.Attacks, SheetEntry{Name: "Copy", Dice: "21d6"})
	if err := edit.CheckDiceLimits(&old); err == nil {
		t.Fatal("second copy of legacy formula accepted")
	}
	edit.Attacks = edit.Attacks[:3]
	edit.Attacks[2].Dice = "1d6+101"
	if err := edit.CheckDiceLimits(&old); err == nil {
		t.Fatal("changed formula outside limits accepted")
	}
	moved := old
	moved.Attacks = nil
	moved.Spells = []SheetEntry{{Name: "Old", Dice: "21d6"}}
	if err := moved.CheckDiceLimits(&old); err == nil {
		t.Fatal("legacy formula moved to another list accepted")
	}
	// The catalog flags legacy formulas instead of offering them.
	c := catalogMap(old)
	if c["attacks/0/dice"].Unavailable == "" || c["attacks/1/dice"].Unavailable == "" || c["attacks/0/attack"].Unavailable != "" {
		t.Fatalf("unavailable flags: %+v %+v", c["attacks/0/dice"], c["attacks/1/dice"])
	}
}

func TestSheetRollHealthHitDicePool(t *testing.T) {
	for text, want := range map[string]map[int]int{
		"":                {},
		"5d8":             {8: 5},
		" 2D8 + d10+1d8 ": {8: 3, 10: 1},
		"0d8":             {},
		"1000d8":          {8: 1000},
		"999d8+2d8":       {8: 1001},
		"1d6+2d12":        {6: 1, 12: 2},
	} {
		got, err := parseHitDice(text)
		if err != nil || !reflect.DeepEqual(got, want) {
			t.Errorf("%q = %v %v", text, got, err)
		}
	}
	for _, bad := range []string{"5d8 (fighter)", "d4", "2d8,1d10", "five"} {
		if _, err := parseHitDice(bad); err == nil {
			t.Errorf("%q accepted", bad)
		}
	}
	d := testSheet()
	d.HitDice = "Fighter 5d10"
	c := catalogMap(d)
	if c["hit_dice"].Unavailable != errHitDiceText.Error() || d.HitDice != "Fighter 5d10" {
		t.Fatalf("legacy text: %+v", c["hit_dice"])
	}
	d.HitDice = "0d8"
	if catalogMap(d)["hit_dice"].Unavailable == "" {
		t.Fatal("exhausted pool offered")
	}
	d.HitDice = "3d8+1d10"
	if a := catalogMap(d)["hit_dice"]; a.Unavailable != "" || !reflect.DeepEqual(a.HitDice, map[int]int{8: 3, 10: 1}) {
		t.Fatalf("mixed pool: %+v", a)
	}
}

func TestSheetRollHealthHitDiceSpend(t *testing.T) {
	pool := map[int]int{8: 3, 10: 1}
	for _, bad := range []map[int]int{{}, {8: 0}, {8: 4}, {10: 2}, {12: 1}, {8: -1, 10: 1}} {
		if _, err := selectHitDice(pool, bad); !errors.Is(err, ErrInvalidRoll) {
			t.Errorf("selection %v accepted", bad)
		}
	}
	if _, err := selectHitDice(map[int]int{8: 25}, map[int]int{8: 21}); err == nil {
		t.Error("21 dice accepted")
	}
	if expr, err := selectHitDice(pool, map[int]int{10: 1, 8: 2}); err != nil || expr != "2d8+1d10" {
		t.Fatalf("expression %q %v", expr, err)
	}
	d := testSheet() // CON 12: +1
	d.HitPointMaximum, d.HitPoints, d.TemporaryHitPoints, d.HitDice = 40, 20, 5, "3d8+1d10"
	h := d.spendHitDice(map[int]int{8: 2, 10: 1}, []int{3, 7, 10})
	if !reflect.DeepEqual(h.Contributions, []int{4, 8, 11}) || h.HealingRolled != 23 || h.HPGained != 20 || d.HitPoints != 40 || d.TemporaryHitPoints != 5 || d.HitDice != "1d8" || h.HitDice != "1d8" {
		t.Fatalf("overheal: %+v hp=%d dice=%q", h, d.HitPoints, d.HitDice)
	}
	d.Abilities["constitution"] = 6 // -2
	d.HitPoints = 10
	h = d.spendHitDice(map[int]int{8: 1}, []int{1})
	if h.HealingRolled != 0 || h.HPGained != 0 || d.HitPoints != 10 || d.HitDice != "" {
		t.Fatalf("negative constitution: %+v hp=%d dice=%q", h, d.HitPoints, d.HitDice)
	}
	// Recovery from 0 HP clears death saves.
	d = testSheet()
	d.HitPointMaximum, d.HitPoints, d.HitDice, d.DeathSaveSuccesses, d.DeathSaveFailures = 10, 0, "2d6", 2, 1
	h = d.spendHitDice(map[int]int{6: 1}, []int{4})
	if d.HitPoints != 5 || d.DeathSaveSuccesses != 0 || d.DeathSaveFailures != 0 || h.Successes != 0 || d.HitDice != "1d6" {
		t.Fatalf("recovery: %+v %+v", h, d)
	}
	d.HitPoints, d.DeathSaveFailures = 0, 3
	if a := catalogMap(d)["hit_dice"]; a.Unavailable == "" {
		t.Fatal("dead character may spend Hit Dice")
	}
}

func TestSheetRollHealthDeathSaves(t *testing.T) {
	dying := func(s, f int) SheetData {
		d := testSheet()
		d.HitPointMaximum, d.HitPoints, d.DeathSaveSuccesses, d.DeathSaveFailures = 10, 0, s, f
		return d
	}
	cases := []struct {
		s, f, face     int
		ws, wf, hp     int
		outcome, state string
	}{
		{0, 0, 10, 1, 0, 0, "success", ""},
		{0, 0, 9, 0, 1, 0, "failure", ""},
		{0, 0, 1, 0, 2, 0, "failure", ""},
		{0, 2, 1, 0, 3, 0, "dead", "dead"},
		{0, 2, 5, 0, 3, 0, "dead", "dead"},
		{2, 0, 15, 3, 0, 0, "stable", "stable"},
		{2, 2, 20, 0, 0, 1, "revived", ""},
	}
	for _, c := range cases {
		d := dying(c.s, c.f)
		if a := catalogMap(d)["death_save"]; a.Unavailable != "" {
			t.Fatalf("death save unavailable at %d/%d", c.s, c.f)
		}
		h := d.rollDeathSave(c.face)
		if d.DeathSaveSuccesses != c.ws || d.DeathSaveFailures != c.wf || d.HitPoints != c.hp || h.Outcome != c.outcome || h.Successes != c.ws || h.Failures != c.wf {
			t.Errorf("%+v: got %d/%d hp %d %+v", c, d.DeathSaveSuccesses, d.DeathSaveFailures, d.HitPoints, h)
		}
		a := catalogMap(d)["death_save"]
		if a.State != c.state || (c.state != "" && a.Unavailable == "") {
			t.Errorf("%+v: state %+v", c, a)
		}
	}
	d := dying(0, 0)
	d.HitPoints = 3
	if catalogMap(d)["death_save"].Unavailable == "" {
		t.Fatal("death save offered above 0 HP")
	}
}

func TestSheetRollHealthManualRecoveryClearsCounters(t *testing.T) {
	if os.Getenv("PGHOST") == "" {
		t.Skip("set PGHOST for migrated disposable database")
	}
	ctx := context.Background()
	store, err := NewStore(ctx)
	if err != nil {
		t.Fatal(err)
	}
	defer store.Close()
	suffix := fmt.Sprint(time.Now().UnixNano())
	owner, err := store.CreateAccount(ctx, "health-"+suffix+"@example.invalid", "Owner")
	if err != nil {
		t.Fatal(err)
	}
	d := testSheet()
	d.HitPointMaximum, d.HitPoints, d.DeathSaveSuccesses, d.DeathSaveFailures = 10, 0, 2, 3
	sheet, err := store.CreateSheet(ctx, owner.ID, "", nil, 2024, d)
	if err != nil {
		t.Fatal(err)
	}
	d.Notes = "still down"
	sheet, err = store.UpdateSheet(ctx, sheet.ID, owner.ID, sheet.Revision, 2024, d)
	if err != nil || sheet.Data.DeathSaveSuccesses != 2 || sheet.Data.DeathSaveFailures != 3 {
		t.Fatalf("counters cleared without recovery: %+v %v", sheet.Data, err)
	}
	d.HitPoints = 4
	sheet, err = store.UpdateSheet(ctx, sheet.ID, owner.ID, sheet.Revision, 2024, d)
	if err != nil || sheet.Data.DeathSaveSuccesses != 0 || sheet.Data.DeathSaveFailures != 0 {
		t.Fatalf("counters kept after recovery: %+v %v", sheet.Data, err)
	}
}
