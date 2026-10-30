package main

import (
	"context"
	"fmt"
	"os"
	"testing"
	"time"
)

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
