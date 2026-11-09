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
	if got := request("/api/campaigns/"+campaign.ID+"/permissions", http.MethodGet, playerSession, "", a.getPermissions); got.Code != http.StatusForbidden {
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
