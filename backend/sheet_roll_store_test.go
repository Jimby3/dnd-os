package main

import (
	"context"
	"errors"
	"fmt"
	"os"
	"sync"
	"testing"
	"time"

	"dnd-os/backend/room"
	"github.com/jackc/pgx/v5/pgxpool"
)

type rollFixture struct {
	store                      *Store
	dm, player, other, outside Account
	campaign, elsewhere        Campaign
}

// newRollFixture makes a campaign with a DM, two players, an outsider, and a second campaign owned by the player.
func newRollFixture(t *testing.T) *rollFixture {
	t.Helper()
	if os.Getenv("PGHOST") == "" {
		t.Skip("set PGHOST for migrated disposable database")
	}
	ctx := context.Background()
	store, err := NewStore(ctx)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(store.Close)
	f := &rollFixture{store: store}
	suffix := fmt.Sprint(time.Now().UnixNano())
	if f.dm, f.campaign, err = store.CreateOwner(ctx, "roll-dm-"+suffix+"@example.invalid", "Dana DM", "roll-password", "Rolls"); err != nil {
		t.Fatal(err)
	}
	for _, a := range []struct {
		to   *Account
		name string
	}{{&f.player, "Pip"}, {&f.other, "Ora"}, {&f.outside, "Out"}} {
		if *a.to, err = store.CreateAccount(ctx, "roll-"+a.name+"-"+suffix+"@example.invalid", a.name); err != nil {
			t.Fatal(err)
		}
	}
	for _, p := range []Account{f.player, f.other} {
		if err = store.AddMembership(ctx, f.campaign.ID, p.ID, RolePlayer); err != nil {
			t.Fatal(err)
		}
	}
	if f.elsewhere, err = store.CreateOwnedCampaign(ctx, f.player.ID, "Elsewhere"); err != nil {
		t.Fatal(err)
	}
	return f
}

// sheet creates a player sheet: 10 HP of 20, Hit Dice 2d8+1d10, CON 12.
func (f *rollFixture) sheet(t *testing.T, campaignID *string, edit func(*SheetData)) CharacterSheet {
	t.Helper()
	d := testSheet()
	d.HitPointMaximum, d.HitPoints, d.HitDice = 20, 10, "2d8+1d10"
	if edit != nil {
		edit(&d)
	}
	s, err := f.store.CreateSheet(context.Background(), f.player.ID, "", campaignID, 2024, d)
	if err != nil {
		t.Fatal(err)
	}
	return s
}

func historyCount(t *testing.T, s *Store, campaignID string) int {
	t.Helper()
	rolls, err := s.LoadRecentDiceRolls(context.Background(), campaignID)
	if err != nil {
		t.Fatal(err)
	}
	return len(rolls)
}

func TestSheetRollTransactionAuthorization(t *testing.T) {
	f := newRollFixture(t)
	ctx := context.Background()
	s := f.sheet(t, &f.campaign.ID, nil)
	stealth := SheetRollRequest{Revision: s.Revision, CampaignID: &f.campaign.ID, Selector: "skill/stealth", Faces: []int{12}}
	for name, c := range map[string]struct {
		actor Account
		req   SheetRollRequest
		want  error
	}{
		"other player":       {f.other, stealth, ErrForbidden},
		"outsider":           {f.outside, stealth, ErrNotFound},
		"player hidden":      {f.player, func() SheetRollRequest { r := stealth; r.Hidden = true; return r }(), ErrForbidden},
		"stale revision":     {f.player, func() SheetRollRequest { r := stealth; r.Revision--; return r }(), ErrConflict},
		"wrong campaign":     {f.player, func() SheetRollRequest { r := stealth; r.CampaignID = &f.elsewhere.ID; return r }(), ErrConflict},
		"claims unassigned":  {f.player, func() SheetRollRequest { r := stealth; r.CampaignID = nil; return r }(), ErrConflict},
		"unknown field":      {f.player, func() SheetRollRequest { r := stealth; r.Selector = "skill/flying"; return r }(), ErrInvalidRoll},
		"bad mode":           {f.player, func() SheetRollRequest { r := stealth; r.Selector = "attacks/0/dice"; r.Mode = "adv"; return r }(), ErrInvalidRoll},
		"forged faces":       {f.player, func() SheetRollRequest { r := stealth; r.Faces = []int{21}; return r }(), ErrInvalidRoll},
		"dice on skill":      {f.player, func() SheetRollRequest { r := stealth; r.HitDice = map[int]int{8: 1}; return r }(), ErrInvalidRoll},
		"unavailable action": {f.player, func() SheetRollRequest { r := stealth; r.Selector = "death_save"; return r }(), ErrInvalidRoll},
	} {
		if _, err := f.store.RollSheet(ctx, c.actor, s.ID, c.req); !errors.Is(err, c.want) {
			t.Errorf("%s: err=%v want %v", name, err, c.want)
		}
	}
	if n := historyCount(t, f.store, f.campaign.ID); n != 0 {
		t.Fatalf("rejected rolls reached history: %d", n)
	}
	// The owner rolls. The DM rolls the same sheet, privately too.
	res, err := f.store.RollSheet(ctx, f.player, s.ID, SheetRollRequest{Revision: s.Revision, CampaignID: &f.campaign.ID, Selector: "skill/stealth", Mode: "adv", Faces: []int{4, 15}})
	if err != nil {
		t.Fatal(err)
	}
	if res.Roll.ID == "" || res.Roll.Total != 24 || res.Roll.RollerName != "Pip" || res.Roll.SheetDetails.Label != "Stealth" || res.Roll.SheetDetails.CharacterName != "Test Hero" || res.Sheet.Revision != s.Revision {
		t.Fatalf("player roll: %+v", res)
	}
	res, err = f.store.RollSheet(ctx, f.dm, s.ID, SheetRollRequest{Revision: s.Revision, CampaignID: &f.campaign.ID, Selector: "initiative", Hidden: true, Faces: []int{9}})
	if err != nil || !res.Roll.Hidden || res.Roll.RollerName != "Dana DM" || res.Roll.Total != 12 {
		t.Fatalf("DM roll: %+v %v", res, err)
	}
	// Players lose sheet rolls with dice.roll. DMs keep them.
	if err = f.store.SavePerms(ctx, f.campaign.ID, f.dm.ID, room.Perms{Defaults: map[string]bool{room.CapDiceRoll: false}}); err != nil {
		t.Fatal(err)
	}
	if _, err = f.store.RollSheet(ctx, f.player, s.ID, stealth); !errors.Is(err, ErrForbidden) {
		t.Fatalf("denied permission: %v", err)
	}
	if _, err = f.store.SheetRolls(ctx, s.ID, f.player.ID); !errors.Is(err, ErrForbidden) {
		t.Fatalf("denied catalog: %v", err)
	}
	if _, err = f.store.RollSheet(ctx, f.dm, s.ID, stealth); err != nil {
		t.Fatalf("DM bypass: %v", err)
	}
	if n := historyCount(t, f.store, f.campaign.ID); n != 3 {
		t.Fatalf("history count %d", n)
	}
}

func TestSheetRollTransactionReassignmentAndPrivateRolls(t *testing.T) {
	f := newRollFixture(t)
	ctx := context.Background()
	s := f.sheet(t, &f.campaign.ID, nil)
	moved, err := f.store.AssignSheet(ctx, s.ID, f.player.ID, s.Revision, &f.elsewhere.ID)
	if err != nil {
		t.Fatal(err)
	}
	if _, err = f.store.RollSheet(ctx, f.player, s.ID, SheetRollRequest{Revision: moved.Revision, CampaignID: &f.campaign.ID, Selector: "initiative", Faces: []int{5}}); !errors.Is(err, ErrConflict) {
		t.Fatalf("roll into old campaign: %v", err)
	}
	if _, err = f.store.RollSheet(ctx, f.dm, s.ID, SheetRollRequest{Revision: moved.Revision, CampaignID: &f.elsewhere.ID, Selector: "initiative", Faces: []int{5}}); !errors.Is(err, ErrNotFound) {
		t.Fatalf("old DM rolled reassigned sheet: %v", err)
	}
	private := f.sheet(t, nil, nil)
	res, err := f.store.RollSheet(ctx, f.player, private.ID, SheetRollRequest{Revision: private.Revision, Selector: "attacks/0/dice", Faces: []int{6}})
	if err != nil || res.Roll.ID != "" || res.Roll.Total != 9 || res.Roll.CreatedAt.IsZero() {
		t.Fatalf("private roll: %+v %v", res, err)
	}
	if _, err = f.store.RollSheet(ctx, f.player, private.ID, SheetRollRequest{Revision: private.Revision, Selector: "attacks/0/dice", Hidden: true, Faces: []int{6}}); !errors.Is(err, ErrInvalidRoll) {
		t.Fatalf("hidden private roll: %v", err)
	}
	if _, err = f.store.RollSheet(ctx, f.dm, private.ID, SheetRollRequest{Revision: private.Revision, Selector: "attacks/0/dice", Faces: []int{6}}); !errors.Is(err, ErrNotFound) {
		t.Fatalf("DM rolled unassigned sheet: %v", err)
	}
	if n := historyCount(t, f.store, f.campaign.ID) + historyCount(t, f.store, f.elsewhere.ID); n != 0 {
		t.Fatalf("private or rejected rolls reached history: %d", n)
	}
	archived, err := f.store.ArchiveSheet(ctx, private.ID, f.player.ID, private.Revision)
	if err != nil {
		t.Fatal(err)
	}
	if _, err = f.store.RollSheet(ctx, f.player, private.ID, SheetRollRequest{Revision: archived.Revision, Selector: "initiative", Faces: []int{5}}); !errors.Is(err, ErrForbidden) {
		t.Fatalf("archived sheet roll: %v", err)
	}
}

func TestSheetRollTransactionHealthCommitsWithHistory(t *testing.T) {
	f := newRollFixture(t)
	ctx := context.Background()
	s := f.sheet(t, &f.campaign.ID, nil)
	spend := SheetRollRequest{Revision: s.Revision, CampaignID: &f.campaign.ID, Selector: "hit_dice", HitDice: map[int]int{8: 1, 10: 1}, Faces: []int{3, 9}}
	// Health updates must preserve other data saved on the sheet.
	if _, err := f.store.pool.Exec(ctx, `UPDATE character_sheets SET data = data || '{"legacy_note":"keep"}'::jsonb WHERE id=$1`, s.ID); err != nil {
		t.Fatal(err)
	}
	// A failed history insert rolls back the health change.
	if _, err := f.store.RollSheet(ctx, Account{ID: f.player.ID, DisplayName: " "}, s.ID, spend); err == nil {
		t.Fatal("blank roller name inserted")
	}
	after, err := f.store.Sheet(ctx, s.ID, f.player.ID)
	if err != nil || after.Revision != s.Revision || after.Data.HitPoints != 10 || after.Data.HitDice != "2d8+1d10" || historyCount(t, f.store, f.campaign.ID) != 0 {
		t.Fatalf("failed insert changed state: %+v %v", after.Data, err)
	}
	res, err := f.store.RollSheet(ctx, f.player, s.ID, spend)
	if err != nil {
		t.Fatal(err)
	}
	var note string
	if err := f.store.pool.QueryRow(ctx, `SELECT data->>'legacy_note' FROM character_sheets WHERE id=$1`, s.ID).Scan(&note); err != nil || note != "keep" {
		t.Fatalf("legacy note: %q, %v", note, err)
	}
	h := res.Roll.SheetDetails.Health
	if res.Roll.Expression != "1d8+1d10" || res.Roll.Total != 14 || h.HPGained != 10 || h.HealingRolled != 14 || res.Sheet.HitPoints != 20 || res.Sheet.HitDice != "1d8" || res.Sheet.Revision != s.Revision+1 {
		t.Fatalf("spend: %+v %+v", res, h)
	}
	saved, _ := f.store.Sheet(ctx, s.ID, f.player.ID)
	if saved.Data.HitPoints != 20 || saved.Data.HitDice != "1d8" || saved.Revision != res.Sheet.Revision {
		t.Fatalf("saved %+v", saved.Data)
	}
	// Death saves update counters. A natural 20 revives.
	down := f.sheet(t, nil, func(d *SheetData) { d.HitPoints, d.DeathSaveFailures = 0, 1 })
	res, err = f.store.RollSheet(ctx, f.player, down.ID, SheetRollRequest{Revision: down.Revision, Selector: "death_save", Mode: "dis", Faces: []int{1, 18}})
	if err != nil || res.Sheet.DeathSaveFailures != 3 || res.Roll.SheetDetails.Health.Outcome != "dead" {
		t.Fatalf("natural 1 with disadvantage: %+v %v", res, err)
	}
	if _, err = f.store.RollSheet(ctx, f.player, down.ID, SheetRollRequest{Revision: res.Sheet.Revision, Selector: "death_save", Faces: []int{20}}); !errors.Is(err, ErrInvalidRoll) {
		t.Fatalf("dead character rolled a death save: %v", err)
	}
	// Plain rolls change no revision.
	res, err = f.store.RollSheet(ctx, f.player, down.ID, SheetRollRequest{Revision: res.Sheet.Revision, Selector: "initiative", Faces: []int{2}})
	if err != nil || res.Sheet.Revision != down.Revision+1 {
		t.Fatalf("plain roll revision: %+v %v", res, err)
	}
}

func TestSheetRollTransactionConcurrentSpends(t *testing.T) {
	f := newRollFixture(t)
	ctx := context.Background()
	s := f.sheet(t, &f.campaign.ID, nil)
	var wg sync.WaitGroup
	errs := make([]error, 8)
	for i := range errs {
		wg.Go(func() {
			_, errs[i] = f.store.RollSheet(ctx, f.player, s.ID, SheetRollRequest{Revision: s.Revision, CampaignID: &f.campaign.ID, Selector: "hit_dice", HitDice: map[int]int{8: 1}, Faces: []int{1}})
		})
	}
	wg.Wait()
	ok := 0
	for _, err := range errs {
		if err == nil {
			ok++
		} else if !errors.Is(err, ErrConflict) {
			t.Fatalf("unexpected error: %v", err)
		}
	}
	saved, _ := f.store.Sheet(ctx, s.ID, f.player.ID)
	if ok != 1 || saved.Data.HitDice != "1d8+1d10" || saved.Revision != s.Revision+1 || historyCount(t, f.store, f.campaign.ID) != 1 {
		t.Fatalf("ok=%d dice=%q rev=%d", ok, saved.Data.HitDice, saved.Revision)
	}
}

func TestSheetRollTransactionOneConnection(t *testing.T) {
	f := newRollFixture(t)
	s := f.sheet(t, &f.campaign.ID, nil)
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()
	pool, err := pgxpool.New(ctx, "pool_max_conns=1")
	if err != nil {
		t.Fatal(err)
	}
	defer pool.Close()
	store := &Store{pool: pool}
	_, err = store.RollSheet(ctx, f.player, s.ID, SheetRollRequest{Revision: s.Revision, CampaignID: s.CampaignID, Selector: "initiative", Faces: []int{10}})
	if err != nil {
		t.Fatal(err)
	}
}
