package room

import (
	"context"
	"encoding/json"
	"fmt"
	"sync"
	"testing"
	"time"
)

type memoryStore struct {
	mu    sync.Mutex
	state State
}

func (m *memoryStore) SaveRoom(_ context.Context, _ string, s State) error {
	m.mu.Lock()
	m.state = s
	m.mu.Unlock()
	return nil
}

func startTestRoom(t *testing.T, clients int) (*Room, []*Client) {
	t.Helper()
	state := Empty()
	state.Tokens["t"] = Token{ID: "t", Name: "hero"}
	r := New("campaign", state, &memoryStore{})
	go r.Run(context.Background())
	list := make([]*Client, clients)
	for i := range list {
		role := Player
		if i == 0 {
			role = DM
		}
		list[i] = &Client{Role: role, Send: make(chan []byte, 128), Done: make(chan struct{})}
		if !r.Join(list[i]) {
			t.Fatal("join failed")
		}
		<-list[i].Send
	}
	return r, list
}
func TestConcurrentClientsReceiveConsistentRevisions(t *testing.T) {
	for _, count := range []int{2, 10} {
		t.Run(fmt.Sprint(count), func(t *testing.T) {
			r, clients := startTestRoom(t, count)
			var wg sync.WaitGroup
			for i := 0; i < count; i++ {
				wg.Add(1)
				go func(i int) {
					defer wg.Done()
					b, _ := json.Marshal(map[string]any{"id": "t", "x": i, "y": i})
					r.Submit(clients[i], Message{Type: "token.move", Payload: b})
				}(i)
			}
			wg.Wait()
			deadline := time.After(3 * time.Second)
			for i := range clients {
				rev := int64(0)
				for rev < int64(count) {
					select {
					case b := <-clients[i].Send:
						var e struct {
							Rev  int64  `json:"rev"`
							Type string `json:"type"`
						}
						_ = json.Unmarshal(b, &e)
						if e.Type == "event" && e.Rev > rev {
							rev = e.Rev
						}
					case <-deadline:
						t.Fatalf("client %d missed revisions", i)
					}
				}
			}
			for _, c := range clients {
				r.Leave(c)
			}
		})
	}
}

func TestPlayerDoesNotReceiveHiddenToken(t *testing.T) {
	r, clients := startTestRoom(t, 2)
	dm, player := clients[0], clients[1]
	_ = r.Submit(dm, Message{Type: "token.update", Payload: json.RawMessage(`{"id":"t","hidden":true}`)})
	select {
	case b := <-player.Send:
		var e struct {
			Change struct {
				Type    string         `json:"type"`
				Payload map[string]any `json:"payload"`
			} `json:"change"`
		}
		if err := json.Unmarshal(b, &e); err != nil {
			t.Fatal(err)
		}
		if e.Change.Type != "token.remove" || e.Change.Payload["id"] != "t" {
			t.Fatalf("unexpected filtered event: %s", b)
		}
	case <-time.After(time.Second):
		t.Fatal("player got no hide event")
	}
	_ = r.Submit(dm, Message{Type: "token.update", Payload: json.RawMessage(`{"id":"t","hidden":false}`)})
	select {
	case b := <-player.Send:
		var e struct {
			Change struct {
				Type string `json:"type"`
			} `json:"change"`
		}
		_ = json.Unmarshal(b, &e)
		if e.Change.Type != "token.add" {
			t.Fatalf("unexpected reveal event: %s", b)
		}
	case <-time.After(time.Second):
		t.Fatal("player got no reveal event")
	}
	for _, c := range clients {
		r.Leave(c)
	}
}
