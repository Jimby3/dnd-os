package main

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"
	"time"

	"dnd-os/backend/room"
	"github.com/coder/websocket"
)

type testRoomStore struct {
	mu    sync.Mutex
	state room.State
}

func (s *testRoomStore) LoadRoom(context.Context, string) (room.State, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.state.Tokens == nil {
		s.state = room.Empty()
		s.state.Tokens["t"] = room.Token{ID: "t", Name: "hero"}
	}
	return s.state, nil
}
func (s *testRoomStore) SaveRoom(_ context.Context, _ string, state room.State) error {
	s.mu.Lock()
	s.state = state
	s.mu.Unlock()
	return nil
}

func TestWebSocketConcurrentRooms(t *testing.T) {
	for _, count := range []int{2, 10} {
		t.Run(fmt.Sprint(count), func(t *testing.T) {
			store := &testRoomStore{}
			hub := room.NewHub(store)
			h := wsHandler(func(_ context.Context, token string) (Account, error) {
				if token != "valid" {
					return Account{}, ErrUnauthorized
				}
				return Account{ID: "member"}, nil
			}, func(context.Context, string, string) (string, error) { return "player", nil }, noTouch, hub)
			ts := httptest.NewServer(h)
			defer ts.Close()
			url := "ws" + strings.TrimPrefix(ts.URL, "http") + "/ws?campaign=test"
			ctx, cancel := context.WithTimeout(context.Background(), 8*time.Second)
			defer cancel()
			conns := make([]*websocket.Conn, count)
			for i := range conns {
				header := http.Header{"Cookie": []string{"session=valid"}}
				conn, _, err := websocket.Dial(ctx, url, &websocket.DialOptions{HTTPHeader: header})
				if err != nil {
					t.Fatal(err)
				}
				conns[i] = conn
				_, b, err := conn.Read(ctx)
				if err != nil {
					t.Fatal(err)
				}
				if !strings.Contains(string(b), `"snapshot"`) {
					t.Fatalf("missing snapshot: %s", b)
				}
			}
			var wg sync.WaitGroup
			for i, c := range conns {
				wg.Add(1)
				go func(i int, c *websocket.Conn) {
					defer wg.Done()
					b, _ := json.Marshal(map[string]any{"type": "token.move", "payload": map[string]any{"id": "t", "x": i, "y": i}})
					if err := c.Write(ctx, websocket.MessageText, b); err != nil {
						t.Error(err)
					}
				}(i, c)
			}
			wg.Wait()
			for i, c := range conns {
				seen := map[int64]bool{}
				for len(seen) < count {
					_, b, err := c.Read(ctx)
					if err != nil {
						t.Fatalf("client %d: %v", i, err)
					}
					var event struct {
						Type string `json:"type"`
						Rev  int64  `json:"rev"`
					}
					if json.Unmarshal(b, &event) == nil && event.Type == "event" {
						seen[event.Rev] = true
					}
				}
				if len(seen) != count {
					t.Fatalf("client %d saw %d revisions", i, len(seen))
				}
				_ = c.Close(websocket.StatusNormalClosure, "")
			}
		})
	}
}

func TestWebSocketRejectsNonMembersBeforeUpgrade(t *testing.T) {
	h := wsHandler(func(context.Context, string) (Account, error) { return Account{ID: "x"}, nil }, func(context.Context, string, string) (string, error) { return "", ErrForbidden }, noTouch, room.NewHub(&testRoomStore{}))
	ts := httptest.NewServer(h)
	defer ts.Close()
	req, _ := http.NewRequest("GET", ts.URL+"/ws?campaign=test", nil)
	req.AddCookie(&http.Cookie{Name: "session", Value: "valid"})
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusForbidden {
		t.Fatalf("status %d", resp.StatusCode)
	}
}

func TestWebSocketReceivesQuestChangeNotification(t *testing.T) {
	hub := room.NewHub(&testRoomStore{})
	h := wsHandler(func(_ context.Context, token string) (Account, error) {
		if token != "valid" {
			return Account{}, ErrUnauthorized
		}
		return Account{ID: "member"}, nil
	}, func(context.Context, string, string) (string, error) { return "player", nil }, noTouch, hub)
	ts := httptest.NewServer(h)
	defer ts.Close()
	ctx, cancel := context.WithTimeout(context.Background(), 4*time.Second)
	defer cancel()
	url := "ws" + strings.TrimPrefix(ts.URL, "http") + "/ws?campaign=quest-notify"
	conn, _, err := websocket.Dial(ctx, url, &websocket.DialOptions{HTTPHeader: http.Header{"Cookie": []string{"session=valid"}}})
	if err != nil {
		t.Fatal(err)
	}
	defer conn.Close(websocket.StatusNormalClosure, "")
	if _, _, err = conn.Read(ctx); err != nil {
		t.Fatal(err)
	}
	hub.Notify("quest-notify", "quests.changed")
	_, b, err := conn.Read(ctx)
	if err != nil || string(b) != `{"type":"quests.changed"}` {
		t.Fatalf("notification=%s err=%v", b, err)
	}
}

func noTouch(context.Context, string, string) error { return nil }
