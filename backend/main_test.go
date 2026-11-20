package main

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"testing"
	"time"

	"dnd-os/backend/room"
)

func TestAccountJSONFields(t *testing.T) {
	data, err := json.Marshal(Account{ID: "id", Email: "email", DisplayName: "name"})
	if err != nil {
		t.Fatal(err)
	}
	var fields map[string]any
	if err := json.Unmarshal(data, &fields); err != nil {
		t.Fatal(err)
	}
	for _, key := range []string{"id", "email", "display_name", "created_at"} {
		if _, ok := fields[key]; !ok {
			t.Fatalf("missing account JSON field %q in %s", key, data)
		}
	}
}

func TestFailureLimiterWindow(t *testing.T) {
	limiter := newFailureLimiter()
	now := time.Now()
	for range 10 {
		limiter.failed("192.0.2.1", now)
	}
	if !limiter.blocked("192.0.2.1", now) {
		t.Fatal("limiter did not block ten recent failures")
	}
	if limiter.blocked("192.0.2.1", now.Add(15*time.Minute)) {
		t.Fatal("limiter did not clear failures at 15 minutes")
	}
}

func TestLoginRateLimit(t *testing.T) {
	if os.Getenv("PGHOST") == "" {
		t.Skip("set PGHOST and related PG* variables to a migrated test database")
	}
	store, err := NewStore(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	defer store.Close()
	a := &app{store: store, failures: newFailureLimiter()}
	for i := 0; i < 11; i++ {
		req := httptest.NewRequest(http.MethodPost, "/api/login", strings.NewReader(`{"email":"missing@example.invalid","password":"bad-password"}`))
		req.Header.Set("X-Client-IP", "192.0.2.88")
		rec := httptest.NewRecorder()
		a.login(rec, req)
		want := http.StatusUnauthorized
		if i == 10 {
			want = http.StatusTooManyRequests
		}
		if rec.Code != want {
			t.Fatalf("attempt %d status=%d want=%d body=%s", i+1, rec.Code, want, rec.Body.String())
		}
		var body map[string]string
		if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil {
			t.Fatal(err)
		}
	}
}

func TestPermissionRESTRejectsPlayerAndUnknownCapability(t *testing.T) {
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
	dm, campaign, err := store.CreateOwner(ctx, "permission-api-dm-"+suffix+"@example.invalid", "DM", "password123", "Permissions")
	if err != nil {
		t.Fatal(err)
	}
	player, err := store.CreateAccount(ctx, "permission-api-player-"+suffix+"@example.invalid", "Player")
	if err != nil {
		t.Fatal(err)
	}
	if err := store.AddMembership(ctx, campaign.ID, player.ID, RolePlayer); err != nil {
		t.Fatal(err)
	}
	playerSession, err := store.CreateSession(ctx, player.ID)
	if err != nil {
		t.Fatal(err)
	}
	dmSession, err := store.CreateSession(ctx, dm.ID)
	if err != nil {
		t.Fatal(err)
	}
	a := &app{store: store, hub: room.NewHub(store)}
	request := func(path, method, session, body string, handler http.HandlerFunc) *httptest.ResponseRecorder {
		req := httptest.NewRequest(method, path, strings.NewReader(body))
		req.Header.Set("Authorization", "Bearer "+session)
		req.SetPathValue("id", campaign.ID)
		rec := httptest.NewRecorder()
		handler(rec, req)
		return rec
	}
	if got := request("/api/campaigns/"+campaign.ID+"/permissions", http.MethodGet, playerSession, "", a.getPermissions); got.Code != http.StatusOK || !strings.Contains(got.Body.String(), `"effective"`) || strings.Contains(got.Body.String(), `"overrides"`) {
		t.Fatalf("player GET status=%d body=%s", got.Code, got.Body.String())
	}
	if got := request("/api/campaigns/"+campaign.ID+"/permissions", http.MethodPut, playerSession, `{"defaults":{}}`, a.putPermissions); got.Code != http.StatusForbidden {
		t.Fatalf("player PUT status=%d body=%s", got.Code, got.Body.String())
	}
	if got := request("/api/campaigns/"+campaign.ID+"/permissions", http.MethodPut, dmSession, `{"defaults":{"unknown":false}}`, a.putPermissions); got.Code != http.StatusBadRequest {
		t.Fatalf("unknown capability status=%d body=%s", got.Code, got.Body.String())
	}
	if got := request("/api/campaigns/"+campaign.ID+"/permissions", http.MethodGet, dmSession, "", a.getPermissions); got.Code != http.StatusOK || !strings.Contains(got.Body.String(), room.CapMapMeasure) || !strings.Contains(got.Body.String(), room.CapQuestStatus) {
		t.Fatalf("measure capability missing from GET: status=%d body=%s", got.Code, got.Body.String())
	}
	if got := request("/api/campaigns/"+campaign.ID+"/permissions", http.MethodPut, dmSession, `{"defaults":{"map.measure":false}}`, a.putPermissions); got.Code != http.StatusOK {
		t.Fatalf("measure capability rejected by PUT: status=%d body=%s", got.Code, got.Body.String())
	}
}

func TestSceneAPIProvidesDMOnlySceneActions(t *testing.T) {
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
	dm, campaign, err := store.CreateOwner(ctx, "scene-api-"+suffix+"@example.invalid", "DM", "password123", "Scenes")
	if err != nil {
		t.Fatal(err)
	}
	player, err := store.CreateAccount(ctx, "scene-player-"+suffix+"@example.invalid", "Player")
	if err != nil {
		t.Fatal(err)
	}
	if err = store.AddMembership(ctx, campaign.ID, player.ID, RolePlayer); err != nil {
		t.Fatal(err)
	}
	dmSession, err := store.CreateSession(ctx, dm.ID)
	if err != nil {
		t.Fatal(err)
	}
	playerSession, err := store.CreateSession(ctx, player.ID)
	if err != nil {
		t.Fatal(err)
	}
	var assetID string
	if err = store.pool.QueryRow(ctx, `SELECT id::text FROM assets WHERE name='Goblin' AND visibility='builtin' AND deleted_at IS NULL`).Scan(&assetID); err != nil {
		t.Fatal(err)
	}
	defer func() {
		if _, err := store.pool.Exec(ctx, `UPDATE assets SET deleted_at=NULL WHERE id=$1`, assetID); err != nil {
			t.Error(err)
		}
	}()
	state := room.Empty()
	state.Assets["placement"] = room.AssetPlacement{ID: "placement", AssetID: assetID, Kind: "token", Image: "/api/assets/" + assetID + "/image?campaign=" + campaign.ID}
	if err = store.SaveRoom(ctx, campaign.ID, state); err != nil {
		t.Fatal(err)
	}
	if _, err = store.pool.Exec(ctx, `UPDATE assets SET deleted_at=now() WHERE id=$1`, assetID); err != nil {
		t.Fatal(err)
	}
	a := &app{store: store, hub: room.NewHub(store)}
	request := func(method, session, body, id string, handler http.HandlerFunc) *httptest.ResponseRecorder {
		req := httptest.NewRequest(method, "/api/campaigns/"+campaign.ID+"/scenes", strings.NewReader(body))
		req.Header.Set("Authorization", "Bearer "+session)
		req.SetPathValue("id", campaign.ID)
		req.SetPathValue("scene", id)
		rec := httptest.NewRecorder()
		handler(rec, req)
		return rec
	}
	if got := request(http.MethodGet, playerSession, "", "", a.scenes); got.Code != 403 {
		t.Fatalf("player list status=%d body=%s", got.Code, got.Body.String())
	}
	if got := request(http.MethodPost, playerSession, `{"name":"Denied"}`, "", a.scenes); got.Code != 403 {
		t.Fatalf("player create status=%d body=%s", got.Code, got.Body.String())
	}
	created := request(http.MethodPost, dmSession, `{"name":"First"}`, "", a.scenes)
	if created.Code != 201 {
		t.Fatalf("create status=%d body=%s", created.Code, created.Body.String())
	}
	var scene room.Scene
	if err = json.Unmarshal(created.Body.Bytes(), &scene); err != nil {
		t.Fatal(err)
	}
	if got := request(http.MethodPost, dmSession, `{"name":"First"}`, "", a.scenes); got.Code != 409 {
		t.Fatalf("duplicate status=%d body=%s", got.Code, got.Body.String())
	}
	list := request(http.MethodGet, dmSession, "", "", a.scenes)
	var listed struct {
		Scenes        []room.Scene `json:"scenes"`
		ActiveSceneID string       `json:"active_scene_id"`
	}
	if err = json.Unmarshal(list.Body.Bytes(), &listed); err != nil || list.Code != 200 || len(listed.Scenes) != 2 || listed.ActiveSceneID != scene.ID {
		t.Fatalf("list status=%d body=%s err=%v", list.Code, list.Body.String(), err)
	}
	var live room.Scene
	for _, item := range listed.Scenes {
		if item.ID == scene.ID && !item.Active {
			t.Fatalf("new scene is not active: %+v", item)
		}
		if item.ID != scene.ID {
			live = item
		}
	}
	// A second DM tab connected to the room hears about the rename.
	rm, err := a.hub.Get(ctx, campaign.ID)
	if err != nil {
		t.Fatal(err)
	}
	watcher := &room.Client{Role: room.DM, Account: dm.ID, Send: make(chan []byte, 16), Done: make(chan struct{})}
	rm.Join(watcher)
	<-watcher.Send
	if got := request(http.MethodPatch, dmSession, `{"name":"Renamed"}`, scene.ID, a.scene); got.Code != 200 {
		t.Fatalf("rename status=%d body=%s", got.Code, got.Body.String())
	}
	select {
	case message := <-watcher.Send:
		if !strings.Contains(string(message), `"scenes.changed"`) {
			t.Fatalf("rename sent %s, want scenes.changed", message)
		}
	case <-time.After(2 * time.Second):
		t.Fatal("rename sent no scenes.changed")
	}
	if got := request(http.MethodDelete, dmSession, "", scene.ID, a.scene); got.Code != 409 {
		t.Fatalf("delete active status=%d body=%s", got.Code, got.Body.String())
	}
	if got := request(http.MethodPost, playerSession, "", live.ID, a.scene); got.Code != 403 {
		t.Fatalf("player switch status=%d body=%s", got.Code, got.Body.String())
	}
	if got := request(http.MethodPost, dmSession, "", live.ID, a.scene); got.Code != 200 {
		t.Fatalf("switch status=%d body=%s", got.Code, got.Body.String())
	}
	imageRequest := httptest.NewRequest(http.MethodGet, "/api/assets/"+assetID+"/image?campaign="+campaign.ID, nil)
	imageRequest.Header.Set("Authorization", "Bearer "+dmSession)
	imageRequest.SetPathValue("asset", assetID)
	imageResponse := httptest.NewRecorder()
	a.assetImage(imageResponse, imageRequest)
	if imageResponse.Code != http.StatusTemporaryRedirect || imageResponse.Header().Get("Location") != "/tokens/goblin.webp" {
		t.Fatalf("placed asset image after switch status=%d location=%s body=%s", imageResponse.Code, imageResponse.Header().Get("Location"), imageResponse.Body.String())
	}
	if got := request(http.MethodDelete, dmSession, "", scene.ID, a.scene); got.Code != 200 {
		t.Fatalf("delete status=%d body=%s", got.Code, got.Body.String())
	}
	if got := request(http.MethodDelete, dmSession, "", scene.ID, a.scene); got.Code != 404 {
		t.Fatalf("unknown delete status=%d body=%s", got.Code, got.Body.String())
	}
}
