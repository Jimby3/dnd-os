package main

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"strconv"
	"strings"
	"testing"
	"time"
)

func testSheet() SheetData {
	return SheetData{Version: 1, Name: "Test Hero", Level: 5, Abilities: map[string]int{
		"strength": 9, "dexterity": 16, "constitution": 12, "intelligence": 10, "wisdom": 14, "charisma": 8,
	}, SaveProficiencies: map[string]bool{"dexterity": true}, SkillProficiencies: map[string]int{"stealth": 2},
		Attacks: []SheetEntry{{Name: "Sword", Dice: "1d8+3"}}}
}
func TestSheetValidationAndModifiers(t *testing.T) {
	d := testSheet()
	if err := d.Validate(); err != nil {
		t.Fatal(err)
	}
	m := d.Modifiers()
	if m.Proficiency != 3 || m.Abilities["strength"] != -1 || m.Saves["dexterity"] != 6 || m.Skills["stealth"] != 9 {
		t.Fatalf("wrong modifiers: %+v", m)
	}
	d.Attacks[0].Dice = "drop table"
	if !errors.Is(d.Validate(), ErrInvalidSheet) {
		t.Fatal("accepted invalid dice")
	}
	d = testSheet()
	d.Abilities["dexterity"] = 31
	if !errors.Is(d.Validate(), ErrInvalidSheet) {
		t.Fatal("accepted invalid score")
	}
}
func TestPDFPreview(t *testing.T) {
	content, err := os.ReadFile("testdata/synthetic-character.pdf")
	if err != nil {
		t.Fatal(err)
	}
	p, err := parsePDFSheet(content)
	if err != nil {
		t.Fatal(err)
	}
	if p.Data.Name != "Test Hero" || p.Data.Level != 3 || p.Data.Abilities["strength"] != 16 || len(p.Data.Spells) != 1 || p.Unmapped != 1 {
		t.Fatalf("unexpected preview: %+v", p)
	}
	if _, err = parsePDFSheet([]byte("not a PDF")); !errors.Is(err, ErrInvalidSheet) {
		t.Fatal("accepted malformed PDF")
	}
	if _, err = parsePDFSheet([]byte("%PDF-1.4\n%%EOF")); !errors.Is(err, ErrInvalidSheet) {
		t.Fatal("accepted incomplete PDF")
	}
}
func TestExternalPDFWidgetMapping(t *testing.T) {
	path := os.Getenv("DNDOS_PDF_SAMPLE")
	if path == "" {
		t.Skip("set DNDOS_PDF_SAMPLE to a local D&D Beyond PDF")
	}
	content, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	fields, err := pdfWidgetValues(content)
	if err != nil {
		t.Fatal(err)
	}
	preview, err := parsePDFSheet(content)
	if err != nil {
		t.Fatal(err)
	}
	t.Logf("PDF widgets: %d mapped, %d unmapped", preview.Mapped, preview.Unmapped)
	if err := preview.Data.Validate(); err != nil {
		t.Fatalf("PDF preview cannot be confirmed: %v", err)
	}
	if preview.Data.Name != fields["CharacterName"] {
		t.Fatal("character name differs from widget")
	}
	if value := fields["CLASS  LEVEL"]; value != "" && preview.Data.Classes != value {
		t.Fatal("class differs from widget")
	}
	for field, actual := range map[string]int{"AC": preview.Data.ArmorClass, "MaxHP": preview.Data.HitPointMaximum, "Init": preview.Data.InitiativeBonus, "Speed": preview.Data.Speed} {
		if value := fields[field]; value != "" {
			want, _ := strconv.Atoi(pdfNumber.FindString(value))
			if actual != want {
				t.Fatalf("%s differs from widget", field)
			}
		}
	}
	for short, ability := range map[string]string{"STR": "strength", "DEX": "dexterity", "CON": "constitution", "INT": "intelligence", "WIS": "wisdom", "CHA": "charisma"} {
		if value := fields[short]; value != "" {
			want, _ := strconv.Atoi(value)
			if preview.Data.Abilities[ability] != want {
				t.Fatalf("%s score differs", ability)
			}
		}
	}
	if value := fields["Wpn1 Damage"]; value != "" {
		found := false
		for _, attack := range preview.Data.Attacks {
			if attack.Name == fields["Wpn Name"] && attack.Dice == pdfDice.FindString(value) && strings.Contains(attack.Detail, value) {
				found = true
			}
		}
		if !found {
			t.Fatal("weapon dice differs from widget")
		}
	}
	for name, value := range fields {
		switch {
		case pdfSpell.MatchString(name):
			found := false
			for _, spell := range preview.Data.Spells {
				if spell.Name == value {
					found = true
					break
				}
			}
			if !found {
				t.Fatalf("spell row %s differs from widget", name)
			}
		case pdfEquipment.MatchString(name):
			found := false
			for _, entry := range preview.Data.Equipment {
				if entry.Name == value {
					found = true
					break
				}
			}
			if !found {
				t.Fatalf("equipment row %s differs from widget", name)
			}
		case strings.HasPrefix(name, "FeaturesTraits"):
			found := false
			for _, entry := range preview.Data.Features {
				if entry.Name == name && entry.Detail == value {
					found = true
					break
				}
			}
			if !found {
				t.Fatalf("feature row %s differs from widget", name)
			}
		case name == "CP" || name == "SP" || name == "EP" || name == "GP" || name == "PP":
			want, _ := strconv.Atoi(value)
			if preview.Data.Currency[strings.ToLower(name)] != want {
				t.Fatalf("currency %s differs from widget", name)
			}
		case strings.HasPrefix(name, "spellSource") || strings.HasPrefix(name, "spellSaveHit") ||
			strings.HasPrefix(name, "spellCastingTime") || strings.HasPrefix(name, "spellRange") ||
			strings.HasPrefix(name, "spellComponents") || strings.HasPrefix(name, "spellDuration") ||
			strings.HasPrefix(name, "spellPage") || strings.HasPrefix(name, "spellNotes") ||
			strings.HasPrefix(name, "spellPrepared"):
			spellName := fields[fmt.Sprintf("spellName%d", pdfIndex(name))]
			found := false
			for _, spell := range preview.Data.Spells {
				if spell.Name == spellName && strings.Contains(spell.Detail, value) {
					found = true
					break
				}
			}
			if spellName != "" && !found {
				t.Fatalf("spell field %s differs from widget", name)
			}
		case strings.HasPrefix(name, "Eq Qty") || strings.HasPrefix(name, "Eq Weight"):
			entryName := fields[fmt.Sprintf("Eq Name%d", pdfIndex(name))]
			found := false
			for _, entry := range preview.Data.Equipment {
				if entry.Name == entryName && strings.Contains(entry.Detail, value) {
					found = true
					break
				}
			}
			if entryName != "" && !found {
				t.Fatalf("equipment field %s differs from widget", name)
			}
		}
	}
	if preview.Mapped < 20 {
		t.Fatalf("too few fields mapped: %d", preview.Mapped)
	}
}
func TestSheetStorageAndPermissions(t *testing.T) {
	if os.Getenv("PGHOST") == "" {
		t.Skip("set PGHOST for migrated disposable database")
	}
	ctx := context.Background()
	store, err := NewStore(ctx)
	if err != nil {
		t.Fatal(err)
	}
	defer store.Close()
	suffix := time.Now().Format("20060102150405.000000000")
	owner, campaign, err := store.CreateOwner(ctx, "sheet-owner-"+suffix+"@example.invalid", "Owner", "sheet-password", "Sheets")
	if err != nil {
		t.Fatal(err)
	}
	dm, err := store.CreateAccount(ctx, "sheet-dm-"+suffix+"@example.invalid", "DM")
	if err != nil {
		t.Fatal(err)
	}
	player, err := store.CreateAccount(ctx, "sheet-player-"+suffix+"@example.invalid", "Player")
	if err != nil {
		t.Fatal(err)
	}
	outsider, err := store.CreateAccount(ctx, "sheet-outsider-"+suffix+"@example.invalid", "Outsider")
	if err != nil {
		t.Fatal(err)
	}
	if err = store.AddMembership(ctx, campaign.ID, dm.ID, RoleDM); err != nil {
		t.Fatal(err)
	}
	if err = store.AddMembership(ctx, campaign.ID, player.ID, RolePlayer); err != nil {
		t.Fatal(err)
	}
	d := testSheet()
	private, err := store.CreateSheet(ctx, player.ID, "", nil, 2024, d)
	if err != nil {
		t.Fatal(err)
	}
	if _, err = store.Sheet(ctx, private.ID, dm.ID); !errors.Is(err, ErrNotFound) {
		t.Fatal("DM read private sheet")
	}
	if _, err = store.CreateSheet(ctx, dm.ID, player.ID, nil, 2024, d); !errors.Is(err, ErrForbidden) {
		t.Fatal("DM created private sheet")
	}
	assigned, err := store.AssignSheet(ctx, private.ID, player.ID, private.Revision, &campaign.ID)
	if err != nil {
		t.Fatal(err)
	}
	if _, err = store.Sheet(ctx, assigned.ID, dm.ID); err != nil {
		t.Fatal(err)
	}
	if _, err = store.Sheet(ctx, assigned.ID, owner.ID); err != nil {
		t.Fatal(err)
	}
	if _, err = store.Sheet(ctx, assigned.ID, outsider.ID); !errors.Is(err, ErrNotFound) {
		t.Fatal("outsider read assigned sheet")
	}
	if visible, err := store.ListSheets(ctx, dm.ID, false, campaign.ID); err != nil || len(visible) != 1 {
		t.Fatalf("DM list: %d %v", len(visible), err)
	}
	if hidden, err := store.ListSheets(ctx, outsider.ID, false, campaign.ID); err != nil || len(hidden) != 0 {
		t.Fatalf("outsider list: %d %v", len(hidden), err)
	}
	if _, err = store.UpdateSheet(ctx, assigned.ID, outsider.ID, assigned.Revision, 2024, d); !errors.Is(err, ErrNotFound) {
		t.Fatal("outsider edited sheet")
	}
	d.Name = "DM edit"
	edited, err := store.UpdateSheet(ctx, assigned.ID, dm.ID, assigned.Revision, 2024, d)
	if err != nil {
		t.Fatal(err)
	}
	if _, err = store.UpdateSheet(ctx, edited.ID, player.ID, assigned.Revision, 2024, d); !errors.Is(err, ErrConflict) {
		t.Fatal("stale revision accepted")
	}
	if _, err = store.CreateSheet(ctx, player.ID, "", &campaign.ID, 2024, testSheet()); !errors.Is(err, ErrSlotTaken) {
		t.Fatal("second campaign sheet accepted")
	}
	archived, err := store.ArchiveSheet(ctx, edited.ID, player.ID, edited.Revision)
	if err != nil {
		t.Fatal(err)
	}
	if archived.CampaignID != nil || archived.ArchivedAt == nil {
		t.Fatal("archive retained campaign")
	}
	if hidden, err := store.ListSheets(ctx, player.ID, false, ""); err != nil || len(hidden) != 0 {
		t.Fatalf("archive in active list: %d %v", len(hidden), err)
	}
	if listed, err := store.ListSheets(ctx, player.ID, true, ""); err != nil || len(listed) != 1 {
		t.Fatalf("archive absent from owner list: %d %v", len(listed), err)
	}
	if _, err = store.Sheet(ctx, archived.ID, dm.ID); !errors.Is(err, ErrNotFound) {
		t.Fatal("DM read archived sheet")
	}
	if _, err = store.RestoreSheet(ctx, archived.ID, dm.ID, archived.Revision); !errors.Is(err, ErrNotFound) {
		t.Fatal("DM restored sheet")
	}
	if _, err = store.RestoreSheet(ctx, archived.ID, player.ID, archived.Revision); err != nil {
		t.Fatal(err)
	}
	created, err := store.CreateSheet(ctx, dm.ID, player.ID, &campaign.ID, 2014, testSheet())
	if err != nil {
		t.Fatal(err)
	}
	if created.OwnerAccountID != player.ID {
		t.Fatal("DM creation assigned wrong owner")
	}
	raw, _ := json.Marshal(testSheet())
	if _, err = store.pool.Exec(ctx, `INSERT INTO character_sheets(owner_account_id,rules_version,data) VALUES('00000000-0000-0000-0000-000000000001',2024,$1)`, raw); err == nil {
		t.Fatal("database accepted missing owner")
	}
	if _, err = store.pool.Exec(ctx, `INSERT INTO character_sheets(owner_account_id,campaign_id,rules_version,data,archived_at) VALUES($1,$2,2024,$3,now())`, player.ID, campaign.ID, raw); err == nil {
		t.Fatal("database accepted archived campaign sheet")
	}
}
