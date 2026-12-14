package main

import (
	"context"
	"errors"
	"fmt"
	"os"
	"reflect"
	"strings"
	"testing"
	"time"

	"dnd-os/backend/room"
	"github.com/jackc/pgx/v5/pgconn"
)

func TestSceneErrorDuplicateName(t *testing.T) {
	duplicate := &pgconn.PgError{Code: "23505", ConstraintName: "scenes_campaign_id_name_key"}
	mapped := sceneError(duplicate)
	if !errors.Is(mapped, room.ErrSceneExists) {
		t.Fatalf("duplicate error=%v", mapped)
	}
	if status := sceneStatus(mapped); status != 409 {
		t.Fatalf("duplicate status=%d want 409", status)
	}
	otherConstraint := &pgconn.PgError{Code: "23505", ConstraintName: "other_key"}
	ordinary := errors.New("storage unavailable")
	for _, err := range []error{otherConstraint, ordinary, nil} {
		if got := sceneError(err); got != err {
			t.Fatalf("sceneError(%v)=%v want unchanged error", err, got)
		}
	}
}

func TestStoreOperationsAndConstraints(t *testing.T) {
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
	owner, err := store.CreateAccount(ctx, "  TASK300-OWNER-"+suffix+"@example.invalid ", " Owner ")
	if err != nil {
		t.Fatal(err)
	}
	if owner.Email != "task300-owner-"+suffix+"@example.invalid" || owner.DisplayName != "Owner" {
		t.Fatalf("CreateAccount returned unnormalized fields: %+v", owner)
	}

	dm, err := store.CreateAccount(ctx, "task300-dm-"+suffix+"@example.invalid", "DM")
	if err != nil {
		t.Fatal(err)
	}
	player, err := store.CreateAccount(ctx, "task300-player-"+suffix+"@example.invalid", "Player")
	if err != nil {
		t.Fatal(err)
	}

	campaign, err := store.CreateCampaign(ctx, " Test campaign ", owner.ID)
	if err != nil {
		t.Fatal(err)
	}
	if campaign.Name != "Test campaign" || campaign.OwnerAccountID != owner.ID {
		t.Fatalf("CreateCampaign returned wrong values: %+v", campaign)
	}
	if err := store.AddMembership(ctx, campaign.ID, dm.ID, RoleDM); err != nil {
		t.Fatal(err)
	}
	if err := store.AddMembership(ctx, campaign.ID, player.ID, RolePlayer); err != nil {
		t.Fatal(err)
	}

	if _, err := store.CreateAccount(ctx, owner.Email, "Duplicate"); err == nil {
		t.Fatal("CreateAccount accepted a duplicate email")
	}
	if _, err := store.CreateCampaign(ctx, "Missing owner", "00000000-0000-0000-0000-000000000001"); err == nil {
		t.Fatal("CreateCampaign accepted a missing owner")
	}
	if err := store.AddMembership(ctx, "00000000-0000-0000-0000-000000000001", dm.ID, RoleDM); err == nil {
		t.Fatal("AddMembership accepted a missing campaign")
	}
	if err := store.AddMembership(ctx, campaign.ID, "00000000-0000-0000-0000-000000000001", RolePlayer); err == nil {
		t.Fatal("AddMembership accepted a missing account")
	}
	if err := store.AddMembership(ctx, campaign.ID, dm.ID, RoleDM); err == nil {
		t.Fatal("AddMembership accepted a duplicate membership")
	}
	if err := store.AddMembership(ctx, campaign.ID, owner.ID, "owner"); err == nil {
		t.Fatal("AddMembership accepted an invalid role")
	}
}

func TestScenesPersistAndStayCampaignScoped(t *testing.T) {
	if os.Getenv("PGHOST") == "" {
		t.Skip("set PGHOST and related PG* variables to a migrated test database")
	}
	ctx := context.Background()
	store, err := NewStore(ctx)
	if err != nil {
		t.Fatal(err)
	}
	suffix := fmt.Sprint(time.Now().UnixNano())
	owner, campaign, err := store.CreateOwner(ctx, "scene-"+suffix+"@example.invalid", "DM", "password123", "Scenes")
	if err != nil {
		t.Fatal(err)
	}
	other, err := store.CreateCampaign(ctx, "Other", owner.ID)
	if err != nil {
		t.Fatal(err)
	}
	state := room.Empty()
	state.Rev = 17
	state.Explored[owner.ID] = map[string]bool{"1:2": true}
	preset, err := store.CreateScene(ctx, campaign.ID, "  Ambush  ", state)
	if err != nil {
		t.Fatal(err)
	}
	if preset.Name != "Ambush" {
		t.Fatalf("name=%q", preset.Name)
	}
	if _, err = store.CreateScene(ctx, campaign.ID, "Ambush", state); !errors.Is(err, ErrSceneExists) {
		t.Fatalf("duplicate error=%v", err)
	}
	if _, err = store.CreateScene(ctx, campaign.ID, "  ", state); !errors.Is(err, ErrSceneName) {
		t.Fatalf("empty name error=%v", err)
	}
	if _, err = store.LoadScene(ctx, other.ID, preset.ID); !errors.Is(err, ErrSceneNotFound) {
		t.Fatalf("cross-campaign load error=%v", err)
	}
	if err = store.RenameScene(ctx, campaign.ID, preset.ID, "Boss fight"); err != nil {
		t.Fatal(err)
	}
	items, err := store.ListScenes(ctx, campaign.ID)
	if err != nil || len(items) != 1 || items[0].Name != "Boss fight" {
		t.Fatalf("list=%+v err=%v", items, err)
	}
	if err = store.SetActiveScene(ctx, campaign.ID, preset.ID); err != nil {
		t.Fatal(err)
	}
	if err = store.DeleteScene(ctx, campaign.ID, preset.ID); !errors.Is(err, ErrSceneActive) {
		t.Fatalf("active delete error=%v", err)
	}
	if active, err := store.ActiveScene(ctx, campaign.ID); err != nil || active != preset.ID {
		t.Fatalf("active=%q err=%v", active, err)
	}
	if err = store.SetActiveScene(ctx, campaign.ID, ""); err != nil {
		t.Fatal(err)
	}
	store.Close()
	store, err = NewStore(ctx)
	if err != nil {
		t.Fatal(err)
	}
	defer store.Close()
	loaded, err := store.LoadScene(ctx, campaign.ID, preset.ID)
	if err != nil || loaded.Rev != 17 || !loaded.Explored[owner.ID]["1:2"] {
		t.Fatalf("restart load=%+v err=%v", loaded, err)
	}
	if err = store.DeleteScene(ctx, campaign.ID, preset.ID); err != nil {
		t.Fatal(err)
	}
	if _, err = store.LoadScene(ctx, campaign.ID, preset.ID); !errors.Is(err, ErrSceneNotFound) {
		t.Fatalf("deleted preset error=%v", err)
	}
}

func TestSceneSwitchCommitsAllWritesOrNone(t *testing.T) {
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
	_, campaign, err := store.CreateOwner(ctx, "switch-"+suffix+"@example.invalid", "DM", "password123", "Switch")
	if err != nil {
		t.Fatal(err)
	}
	a, err := store.CreateScene(ctx, campaign.ID, "A", room.Empty())
	if err != nil {
		t.Fatal(err)
	}
	b, err := store.CreateScene(ctx, campaign.ID, "B", room.Empty())
	if err != nil {
		t.Fatal(err)
	}
	if err = store.SetActiveScene(ctx, campaign.ID, a.ID); err != nil {
		t.Fatal(err)
	}
	saved := room.Empty()
	saved.Tokens["a"] = room.Token{ID: "a"}
	live := room.Empty()
	live.Rev = 9
	live.Tokens["b"] = room.Token{ID: "b"}

	// A failed write leaves the scene, the active scene, and the live table unchanged.
	if err = store.SwitchScene(ctx, campaign.ID, a.ID, saved, "00000000-0000-0000-0000-000000000000", live); !errors.Is(err, ErrSceneNotFound) {
		t.Fatalf("missing target error=%v", err)
	}
	if got, _ := store.LoadScene(ctx, campaign.ID, a.ID); len(got.Tokens) != 0 {
		t.Fatalf("failed switch saved scene A: %+v", got.Tokens)
	}
	if active, _ := store.ActiveScene(ctx, campaign.ID); active != a.ID {
		t.Fatalf("failed switch changed active scene to %q", active)
	}
	if got, _ := store.LoadRoom(ctx, campaign.ID); got.Rev != 0 {
		t.Fatalf("failed switch wrote room_state rev %d", got.Rev)
	}

	if err = store.SwitchScene(ctx, campaign.ID, a.ID, saved, b.ID, live); err != nil {
		t.Fatal(err)
	}
	if got, _ := store.LoadScene(ctx, campaign.ID, a.ID); got.Tokens["a"].ID != "a" {
		t.Fatalf("scene A not saved: %+v", got.Tokens)
	}
	if active, _ := store.ActiveScene(ctx, campaign.ID); active != b.ID {
		t.Fatalf("active=%q want B", active)
	}
	if got, _ := store.LoadRoom(ctx, campaign.ID); got.Rev != 9 || got.Tokens["b"].ID != "b" {
		t.Fatalf("live table not saved: %+v", got)
	}
}

func TestDiceRollsPersistAndStayScopedToCampaign(t *testing.T) {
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
	owner, campaign, err := store.CreateOwner(ctx, "dice-"+suffix+"@example.invalid", "Dice Roller", "dice-password", "Dice campaign")
	if err != nil {
		t.Fatal(err)
	}
	other, err := store.CreateCampaign(ctx, "Other campaign", owner.ID)
	if err != nil {
		t.Fatal(err)
	}
	want := room.DiceRoll{RollerAccountID: owner.ID, RollerName: "Dice Roller", Expression: "2d6+3", Dice: []int{2, 5}, Modifier: 3, Total: 10}
	saved, err := store.SaveDiceRoll(ctx, campaign.ID, want)
	if err != nil {
		t.Fatal(err)
	}
	if saved.ID == "" || saved.CreatedAt.IsZero() {
		t.Fatalf("database did not return roll identity: %+v", saved)
	}
	loaded, err := store.LoadRecentDiceRolls(ctx, campaign.ID)
	if err != nil || len(loaded) != 1 {
		t.Fatalf("loaded=%+v err=%v", loaded, err)
	}
	if loaded[0].ID != saved.ID || loaded[0].RollerName != want.RollerName || loaded[0].Expression != want.Expression || loaded[0].Total != want.Total || len(loaded[0].Dice) != 2 || loaded[0].Dice[0] != 2 || loaded[0].Dice[1] != 5 {
		t.Fatalf("reloaded roll differs: %+v", loaded[0])
	}
	hidden := room.DiceRoll{RollerAccountID: owner.ID, RollerName: "Dice Roller", Expression: "2d20kh1", Dice: []int{3, 18}, Total: 18, Mode: "adv", KeptIndex: 1, Hidden: true, Throws: []byte(`{"steps":9}`)}
	hsaved, err := store.SaveDiceRoll(ctx, campaign.ID, hidden)
	if err != nil {
		t.Fatal(err)
	}
	loaded, err = store.LoadRecentDiceRolls(ctx, campaign.ID)
	if err != nil || len(loaded) != 2 || !loaded[1].Hidden || loaded[1].Mode != "adv" || loaded[1].KeptIndex != 1 || string(loaded[1].Throws) != `{"steps": 9}` {
		t.Fatalf("hidden roll reload: %+v err=%v", loaded, err)
	}
	older, err := store.LoadDiceHistory(ctx, campaign.ID, hsaved.ID, false, 10)
	if err != nil || len(older) != 1 || older[0].ID != saved.ID {
		t.Fatalf("history before hidden: %+v err=%v", older, err)
	}
	none, err := store.LoadDiceHistory(ctx, campaign.ID, saved.ID, true, 10)
	if err != nil || len(none) != 0 {
		t.Fatalf("history before oldest: %+v err=%v", none, err)
	}
	separate, err := store.LoadRecentDiceRolls(ctx, other.ID)
	if err != nil || len(separate) != 0 {
		t.Fatalf("other campaign rolls=%+v err=%v", separate, err)
	}
}

func TestChatMessagesFilterPageAndValidateMembers(t *testing.T) {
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
	dm, campaign, err := store.CreateOwner(ctx, "chat-dm-"+suffix+"@example.invalid", "DM", "chat-password", "Chat campaign")
	if err != nil {
		t.Fatal(err)
	}
	a, err := store.CreateAccount(ctx, "chat-a-"+suffix+"@example.invalid", "A")
	if err != nil {
		t.Fatal(err)
	}
	b, err := store.CreateAccount(ctx, "chat-b-"+suffix+"@example.invalid", "B")
	if err != nil {
		t.Fatal(err)
	}
	c, err := store.CreateAccount(ctx, "chat-c-"+suffix+"@example.invalid", "C")
	if err != nil {
		t.Fatal(err)
	}
	for _, member := range []string{a.ID, b.ID, c.ID} {
		if err := store.AddMembership(ctx, campaign.ID, member, RolePlayer); err != nil {
			t.Fatal(err)
		}
	}
	private, err := store.SaveChatMessage(ctx, campaign.ID, room.ChatMessage{SenderAccountID: a.ID, SenderName: "A", Text: "private", To: []string{b.ID}})
	if err != nil {
		t.Fatal(err)
	}
	if err := store.pool.QueryRow(ctx, `UPDATE chat_messages SET created_at='2026-01-01T00:00:00Z' WHERE id=$1 RETURNING created_at`, private.ID).Scan(&private.CreatedAt); err != nil {
		t.Fatal(err)
	}
	group, err := store.SaveChatMessage(ctx, campaign.ID, room.ChatMessage{SenderAccountID: dm.ID, SenderName: "DM", Text: "group"})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := store.SaveChatMessage(ctx, campaign.ID, room.ChatMessage{SenderAccountID: a.ID, SenderName: "A", Text: "bad", To: []string{c.ID, "00000000-0000-0000-0000-000000000001"}}); err == nil {
		t.Fatal("accepted a non-member recipient")
	}
	for _, account := range []string{a.ID, b.ID} {
		messages, err := store.LoadRecentChatMessages(ctx, campaign.ID, account, 50)
		if err != nil || len(messages) != 2 {
			t.Fatalf("recent for %s: %+v %v", account, messages, err)
		}
	}
	for _, account := range []string{c.ID, dm.ID} {
		messages, err := store.LoadRecentChatMessages(ctx, campaign.ID, account, 50)
		if err != nil || len(messages) != 1 || messages[0].ID != group.ID {
			t.Fatalf("private message leaked to non-recipient: %+v %v", messages, err)
		}
	}
	older, err := store.LoadChatHistory(ctx, campaign.ID, a.ID, group.ID, 50)
	if err != nil || len(older) != 1 || older[0].ID != private.ID {
		t.Fatalf("sender history: %+v %v", older, err)
	}
	older, err = store.LoadChatHistory(ctx, campaign.ID, c.ID, group.ID, 50)
	if err != nil || len(older) != 0 {
		t.Fatalf("non-recipient history: %+v %v", older, err)
	}
}

func TestCampaignPermissionsPersistAndValidateMembers(t *testing.T) {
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
	dm, campaign, err := store.CreateOwner(ctx, "perms-dm-"+suffix+"@example.invalid", "DM", "password123", "Permissions")
	if err != nil {
		t.Fatal(err)
	}
	player, err := store.CreateAccount(ctx, "perms-player-"+suffix+"@example.invalid", "Player")
	if err != nil {
		t.Fatal(err)
	}
	if err := store.AddMembership(ctx, campaign.ID, player.ID, RolePlayer); err != nil {
		t.Fatal(err)
	}
	other, err := store.CreateAccount(ctx, "perms-other-"+suffix+"@example.invalid", "Other")
	if err != nil {
		t.Fatal(err)
	}
	empty, err := store.LoadPerms(ctx, campaign.ID)
	if err != nil || len(empty.Defaults) != 0 || len(empty.Overrides) != 0 {
		t.Fatalf("missing row permissions=%+v err=%v", empty, err)
	}
	want := room.Perms{Defaults: map[string]bool{room.CapDiceRoll: false}, Overrides: map[string]map[string]bool{player.ID: {room.CapTokenMove: false}}}
	if err := store.SavePerms(ctx, campaign.ID, dm.ID, want); err != nil {
		t.Fatal(err)
	}
	got, err := store.LoadPerms(ctx, campaign.ID)
	if err != nil || got.Allowed(player.ID, room.CapDiceRoll) || got.Allowed(player.ID, room.CapTokenMove) {
		t.Fatalf("loaded permissions=%+v err=%v", got, err)
	}
	if err := store.SavePerms(ctx, campaign.ID, player.ID, want); !errors.Is(err, ErrForbidden) {
		t.Fatalf("non-DM save error=%v", err)
	}
	bad := room.Perms{Overrides: map[string]map[string]bool{other.ID: {room.CapCombat: false}}}
	if err := store.SavePerms(ctx, campaign.ID, dm.ID, bad); err == nil {
		t.Fatal("accepted override for non-member")
	}
}

func TestAuthInvitesAndSessions(t *testing.T) {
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
	owner, campaign, err := store.CreateOwner(ctx, "owner-"+suffix+"@example.invalid", "Owner", "owner-password", "Campaign")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := store.CheckLogin(ctx, owner.Email, "wrong-password"); err == nil {
		t.Fatal("wrong password succeeded")
	}
	session, err := store.CreateSession(ctx, owner.ID)
	if err != nil {
		t.Fatal(err)
	}
	if account, err := store.SessionAccount(ctx, session); err != nil || account.ID != owner.ID {
		t.Fatalf("session lookup: account=%+v err=%v", account, err)
	}
	if err := store.ResetPassword(ctx, owner.Email, "updated-password"); err != nil {
		t.Fatal(err)
	}
	if _, err := store.SessionAccount(ctx, session); err == nil {
		t.Fatal("password reset left an old session valid")
	}
	if _, err := store.CheckLogin(ctx, owner.Email, "updated-password"); err != nil {
		t.Fatalf("new password failed: %v", err)
	}
	session, err = store.CreateSession(ctx, owner.ID)
	if err != nil {
		t.Fatal(err)
	}
	if err := store.DeleteSession(ctx, session); err != nil {
		t.Fatal(err)
	}
	if _, err := store.SessionAccount(ctx, session); err == nil {
		t.Fatal("deleted session remained valid")
	}

	nonOwner, err := store.CreateAccount(ctx, "other-"+suffix+"@example.invalid", "Other")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := store.CheckLogin(ctx, nonOwner.Email, "any-password"); !errors.Is(err, ErrUnauthorized) {
		t.Fatalf("account without password hash logged in: %v", err)
	}
	if _, err := store.CreateInvite(ctx, campaign.ID, nonOwner.ID, RolePlayer); err == nil {
		t.Fatal("non-owner created invite")
	}
	invite, err := store.CreateInvite(ctx, campaign.ID, owner.ID, RolePlayer)
	if err != nil {
		t.Fatal(err)
	}
	newAccount, err := store.AcceptInviteNewAccount(ctx, invite, "new-"+suffix+"@example.invalid", "New player", "player-password")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := store.InviteInfo(ctx, invite); err == nil {
		t.Fatal("used invite remained available")
	}
	if _, err := store.AcceptInviteNewAccount(ctx, invite, "second-"+suffix+"@example.invalid", "Second", "player-password"); err == nil {
		t.Fatal("invite was used twice")
	}
	members, err := store.CampaignMembers(ctx, campaign.ID, owner.ID)
	if err != nil || len(members) != 2 {
		t.Fatalf("members=%v err=%v", members, err)
	}
	if memberships, err := store.ListMyCampaigns(ctx, newAccount.ID); err != nil || len(memberships) != 1 {
		t.Fatalf("campaigns=%v err=%v", memberships, err)
	}

	otherInvite, err := store.CreateInvite(ctx, campaign.ID, owner.ID, RoleDM)
	if err != nil {
		t.Fatal(err)
	}
	if err := store.AcceptInviteExisting(ctx, otherInvite, nonOwner.ID); err != nil {
		t.Fatal(err)
	}
	if err := store.AcceptInviteExisting(ctx, otherInvite, nonOwner.ID); !errors.Is(err, ErrNotFound) {
		t.Fatalf("second accept error=%v", err)
	}
	alreadyInvite, err := store.CreateInvite(ctx, campaign.ID, owner.ID, RolePlayer)
	if err != nil {
		t.Fatal(err)
	}
	if err := store.AcceptInviteExisting(ctx, alreadyInvite, nonOwner.ID); !errors.Is(err, ErrAlreadyMember) {
		t.Fatalf("existing member error=%v", err)
	}
	if _, err := store.InviteInfo(ctx, alreadyInvite); err != nil {
		t.Fatalf("member rejection consumed invite: %v", err)
	}
	if err := store.DeleteAccountSessions(ctx, owner.ID); err != nil {
		t.Fatal(err)
	}
}

func TestInviteConcurrentAccept(t *testing.T) {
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
	owner, campaign, err := store.CreateOwner(ctx, "concurrent-owner-"+suffix+"@example.invalid", "Owner", "owner-password", "Campaign")
	if err != nil {
		t.Fatal(err)
	}
	invite, err := store.CreateInvite(ctx, campaign.ID, owner.ID, RolePlayer)
	if err != nil {
		t.Fatal(err)
	}
	start := make(chan struct{})
	results := make(chan error, 2)
	for i := 0; i < 2; i++ {
		go func(i int) {
			<-start
			_, e := store.AcceptInviteNewAccount(ctx, invite, fmt.Sprintf("race-%d-%s@example.invalid", i, suffix), "Race", "player-password")
			results <- e
		}(i)
	}
	close(start)
	first, second := <-results, <-results
	if (first == nil) == (second == nil) {
		t.Fatalf("concurrent accepts returned %v and %v", first, second)
	}
}

func TestCreateOwnedCampaignLimitAndValidation(t *testing.T) {
	if os.Getenv("PGHOST") == "" {
		t.Skip("set PGHOST and related PG* variables to a migrated test database")
	}
	ctx := context.Background()
	store, err := NewStore(ctx)
	if err != nil {
		t.Fatal(err)
	}
	defer store.Close()
	owner, _, err := store.CreateOwner(ctx, "create-"+fmt.Sprint(time.Now().UnixNano())+"@example.invalid", "Owner", "owner-password", "Campaign 1")
	if err != nil {
		t.Fatal(err)
	}
	for _, name := range []string{"", "   ", strings.Repeat("x", 81)} {
		if _, err := store.CreateOwnedCampaign(ctx, owner.ID, name); !errors.Is(err, ErrInvalidName) {
			t.Fatalf("name %q err=%v", name, err)
		}
	}
	for i := 2; i <= 10; i++ {
		c, err := store.CreateOwnedCampaign(ctx, owner.ID, fmt.Sprintf("  Campaign %d ", i))
		if err != nil || c.OwnerAccountID != owner.ID || c.Name != fmt.Sprintf("Campaign %d", i) {
			t.Fatalf("campaign %d: %+v %v", i, c, err)
		}
	}
	if _, err := store.CreateOwnedCampaign(ctx, owner.ID, "Eleven"); !errors.Is(err, ErrCampaignLimit) {
		t.Fatalf("limit err=%v", err)
	}
	items, err := store.ListMyCampaigns(ctx, owner.ID)
	if err != nil || len(items) != 10 {
		t.Fatalf("items=%d err=%v", len(items), err)
	}
	for _, item := range items {
		if item.Role != RoleDM {
			t.Fatalf("role=%v", item.Role)
		}
	}
}

func TestSheetRollHistoryStoresDetailsBesideLegacyRows(t *testing.T) {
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
	owner, campaign, err := store.CreateOwner(ctx, "sheet-history-"+suffix+"@example.invalid", "Roller", "dice-password", "Sheet history")
	if err != nil {
		t.Fatal(err)
	}
	legacy, err := store.SaveDiceRoll(ctx, campaign.ID, room.DiceRoll{RollerAccountID: owner.ID, RollerName: "Roller", Expression: "1d20", Dice: []int{7}, Total: 7})
	if err != nil {
		t.Fatal(err)
	}
	details := &room.SheetDetails{SheetID: "sheet-1", CharacterName: "Test Hero", Selector: "skill/stealth", Label: "Stealth",
		Modifiers: []room.SheetModifier{{Label: "Dexterity", Value: 3}, {Label: "Expertise", Value: 6}}}
	tx, err := store.pool.Begin(ctx)
	if err != nil {
		t.Fatal(err)
	}
	labeled, err := insertDiceRoll(ctx, tx, campaign.ID, room.DiceRoll{RollerAccountID: owner.ID, RollerName: "Roller", Expression: "2d20kh1+9", Dice: []int{4, 15}, Modifier: 9, Total: 24, Mode: "adv", KeptIndex: 1, SheetDetails: details})
	if err != nil {
		t.Fatal(err)
	}
	if err = tx.Commit(ctx); err != nil {
		t.Fatal(err)
	}
	health := &room.SheetDetails{SheetID: "sheet-1", CharacterName: "Test Hero", Selector: "hit_dice", Label: "Hit Dice", Modifiers: []room.SheetModifier{{Label: "Constitution per die", Value: -2}},
		Health: &room.SheetHealth{Kind: "hit_dice", Contributions: []int{0, 6}, HealingRolled: 6, HPBefore: 8, HPAfter: 10, HPGained: 2, HitDice: "1d8"}}
	healed, err := store.SaveDiceRoll(ctx, campaign.ID, room.DiceRoll{RollerAccountID: owner.ID, RollerName: "Roller", Expression: "2d8", Dice: []int{1, 8}, Total: 6, SheetDetails: health})
	if err != nil {
		t.Fatal(err)
	}
	recent, err := store.LoadRecentDiceRolls(ctx, campaign.ID)
	if err != nil || len(recent) != 3 {
		t.Fatalf("recent=%+v err=%v", recent, err)
	}
	if recent[0].ID != legacy.ID || recent[0].SheetDetails != nil {
		t.Fatalf("legacy row: %+v", recent[0])
	}
	if recent[1].ID != labeled.ID || !reflect.DeepEqual(recent[1].SheetDetails, details) || recent[1].KeptIndex != 1 || recent[1].Total != 24 {
		t.Fatalf("labeled row: %+v", recent[1])
	}
	if recent[2].ID != healed.ID || !reflect.DeepEqual(recent[2].SheetDetails, health) || recent[2].Total != 6 || recent[2].Dice[0] != 1 {
		t.Fatalf("health row: %+v", recent[2].SheetDetails)
	}
	page, err := store.LoadDiceHistory(ctx, campaign.ID, healed.ID, false, 10)
	if err != nil || len(page) != 2 || page[0].ID != labeled.ID || !reflect.DeepEqual(page[0].SheetDetails, details) || page[1].SheetDetails != nil {
		t.Fatalf("history page=%+v err=%v", page, err)
	}
}
