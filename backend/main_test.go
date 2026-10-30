package main

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"testing"
	"time"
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
