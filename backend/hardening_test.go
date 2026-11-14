package main

import (
	"context"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/coder/websocket"
)

func TestDeleteAssetRoleComesFromUploadCampaign(t *testing.T) {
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
	dmA, campaignA, err := store.CreateOwner(ctx, "asset-dm-a-"+suffix+"@example.invalid", "DM A", "password123", "A")
	if err != nil {
		t.Fatal(err)
	}
	dmB, campaignB, err := store.CreateOwner(ctx, "asset-dm-b-"+suffix+"@example.invalid", "DM B", "password123", "B")
	if err != nil {
		t.Fatal(err)
	}
	uploader, err := store.CreateAccount(ctx, "asset-up-"+suffix+"@example.invalid", "Uploader")
	if err != nil {
		t.Fatal(err)
	}
	var assetID string
	if err = store.pool.QueryRow(ctx, `INSERT INTO assets (name,kind,owner_account_id,upload_campaign_id,visibility,image_path,mime_type) VALUES ('t460','token',$1,$2,'shared','x','image/png') RETURNING id::text`, uploader.ID, campaignA.ID).Scan(&assetID); err != nil {
		t.Fatal(err)
	}
	a := &app{store: store}
	del := func(account Account, query string) int {
		session, err := store.CreateSession(ctx, account.ID)
		if err != nil {
			t.Fatal(err)
		}
		req := httptest.NewRequest(http.MethodDelete, "/api/assets/"+assetID+query, nil)
		req.Header.Set("Authorization", "Bearer "+session)
		req.SetPathValue("asset", assetID)
		rec := httptest.NewRecorder()
		a.deleteAsset(rec, req)
		return rec.Code
	}
	if got := del(dmB, "?campaign="+campaignB.ID); got != http.StatusForbidden {
		t.Fatalf("DM of campaign B status=%d, want 403", got)
	}
	if got := del(dmA, "?campaign="+campaignB.ID); got != http.StatusNoContent {
		t.Fatalf("DM of upload campaign status=%d, want 204", got)
	}
}

func TestExpiredSessionAndInviteAreRejected(t *testing.T) {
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
	owner, campaign, err := store.CreateOwner(ctx, "expiry-"+suffix+"@example.invalid", "Owner", "password123", "Expiry")
	if err != nil {
		t.Fatal(err)
	}
	session, err := store.CreateSession(ctx, owner.ID)
	if err != nil {
		t.Fatal(err)
	}
	invite, err := store.CreateInvite(ctx, campaign.ID, owner.ID, RolePlayer)
	if err != nil {
		t.Fatal(err)
	}
	if _, err = store.SessionAccount(ctx, session); err != nil {
		t.Fatalf("fresh session rejected: %v", err)
	}
	if _, err = store.InviteInfo(ctx, invite); err != nil {
		t.Fatalf("fresh invite rejected: %v", err)
	}
	if _, err = store.pool.Exec(ctx, `UPDATE sessions SET created_at=now()-interval '91 days' WHERE account_id=$1`, owner.ID); err != nil {
		t.Fatal(err)
	}
	if _, err = store.pool.Exec(ctx, `UPDATE campaign_invites SET created_at=now()-interval '31 days' WHERE campaign_id=$1`, campaign.ID); err != nil {
		t.Fatal(err)
	}
	if _, err = store.SessionAccount(ctx, session); err == nil {
		t.Fatal("expired session accepted")
	}
	if _, err = store.InviteInfo(ctx, invite); err == nil {
		t.Fatal("expired invite info returned")
	}
	if err = store.AcceptInviteExisting(ctx, invite, owner.ID); err == nil {
		t.Fatal("expired invite accepted")
	}
}

func TestLogRequestsKeepsWebSocketUpgrade(t *testing.T) {
	srv := httptest.NewServer(logRequests(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		c, err := websocket.Accept(w, r, nil)
		if err != nil {
			return
		}
		c.Close(websocket.StatusNormalClosure, "")
	})))
	defer srv.Close()
	c, _, err := websocket.Dial(context.Background(), "ws"+strings.TrimPrefix(srv.URL, "http"), nil)
	if err != nil {
		t.Fatalf("dial through logRequests: %v", err)
	}
	c.Close(websocket.StatusNormalClosure, "")
}
