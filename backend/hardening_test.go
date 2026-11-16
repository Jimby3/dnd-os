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

	"dnd-os/backend/room"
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

func TestSharedAssetsStayInUploadCampaign(t *testing.T) {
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
	dmA, campaignA, err := store.CreateOwner(ctx, "scope-dm-a-"+suffix+"@example.invalid", "DM A", "password123", "A")
	if err != nil {
		t.Fatal(err)
	}
	dmB, campaignB, err := store.CreateOwner(ctx, "scope-dm-b-"+suffix+"@example.invalid", "DM B", "password123", "B")
	if err != nil {
		t.Fatal(err)
	}
	player, err := store.CreateAccount(ctx, "scope-player-"+suffix+"@example.invalid", "Player")
	if err != nil {
		t.Fatal(err)
	}
	if err = store.AddMembership(ctx, campaignA.ID, player.ID, RolePlayer); err != nil {
		t.Fatal(err)
	}
	image := t.TempDir() + "/map.png"
	if err = os.WriteFile(image, []byte("\x89PNG\r\n\x1a\n"), 0600); err != nil {
		t.Fatal(err)
	}
	var assetID string
	if err = store.pool.QueryRow(ctx, `INSERT INTO assets (name,kind,owner_account_id,upload_campaign_id,visibility,image_path,mime_type) VALUES ($1,'map',$2,$3,'shared',$4,'image/png') RETURNING id::text`, "t462-"+suffix, dmA.ID, campaignA.ID, image).Scan(&assetID); err != nil {
		t.Fatal(err)
	}
	a := &app{store: store}
	call := func(account Account, method, campaign string, handler http.HandlerFunc) *httptest.ResponseRecorder {
		session, err := store.CreateSession(ctx, account.ID)
		if err != nil {
			t.Fatal(err)
		}
		req := httptest.NewRequest(method, "/?campaign="+campaign+"&name=t462-"+suffix, nil)
		req.Header.Set("Authorization", "Bearer "+session)
		req.SetPathValue("id", campaign)
		req.SetPathValue("asset", assetID)
		rec := httptest.NewRecorder()
		handler(rec, req)
		return rec
	}
	if rec := call(dmB, http.MethodGet, campaignB.ID, a.assets); rec.Code != 200 || strings.Contains(rec.Body.String(), assetID) {
		t.Fatalf("DM of another campaign search=%d %s, want 200 without the asset", rec.Code, rec.Body)
	}
	if rec := call(dmB, http.MethodGet, campaignB.ID, a.assetImage); rec.Code != http.StatusForbidden {
		t.Fatalf("DM of another campaign image=%d, want 403", rec.Code)
	}
	if _, _, _, err := store.ResolveAsset(ctx, campaignB.ID, dmB.ID, assetID); err == nil {
		t.Fatal("DM of another campaign placed the asset")
	}
	for _, method := range []string{http.MethodGet, http.MethodPost} {
		if rec := call(player, method, campaignA.ID, a.assets); rec.Code != http.StatusForbidden {
			t.Fatalf("player %s library=%d, want 403", method, rec.Code)
		}
	}
	if rec := call(player, http.MethodGet, campaignA.ID, a.assetImage); rec.Code != http.StatusForbidden {
		t.Fatalf("player with unplaced asset image=%d, want 403", rec.Code)
	}
	if rec := call(dmA, http.MethodGet, campaignA.ID, a.assets); rec.Code != 200 || !strings.Contains(rec.Body.String(), assetID) {
		t.Fatalf("DM search=%d %s, want the asset", rec.Code, rec.Body)
	}
	if rec := call(dmA, http.MethodGet, campaignA.ID, a.assetImage); rec.Code != http.StatusOK {
		t.Fatalf("DM image=%d, want 200", rec.Code)
	}
	state := room.Empty()
	state.Map = &room.Map{AssetID: assetID}
	if err = store.SaveRoom(ctx, campaignA.ID, state); err != nil {
		t.Fatal(err)
	}
	if rec := call(player, http.MethodGet, campaignA.ID, a.assetImage); rec.Code != http.StatusOK {
		t.Fatalf("player with placed asset image=%d, want 200", rec.Code)
	}
	if _, _, _, err := store.ResolveAsset(ctx, campaignA.ID, dmA.ID, assetID); err != nil {
		t.Fatalf("DM could not place the asset: %v", err)
	}
}
