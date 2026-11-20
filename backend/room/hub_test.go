package room

import (
	"context"
	"sync"
	"sync/atomic"
	"testing"
	"time"
)

// blockingStore holds the first SaveRoom until release closes, so a test can act while a room shuts down.
type blockingStore struct {
	saving  chan struct{}
	release chan struct{}
	once    sync.Once
}

func newBlockingStore() *blockingStore {
	return &blockingStore{saving: make(chan struct{}), release: make(chan struct{})}
}
func (s *blockingStore) LoadRoom(context.Context, string) (State, error) { return Empty(), nil }
func (s *blockingStore) SaveRoom(context.Context, string, State) error {
	s.once.Do(func() { close(s.saving) })
	<-s.release
	return nil
}

// roomShuttingDown joins one client and makes it leave. It returns while the room saves and is still in the hub.
func roomShuttingDown(t *testing.T, h *Hub, s *blockingStore) *Room {
	t.Helper()
	r, err := h.Get(context.Background(), "c")
	if err != nil {
		t.Fatal(err)
	}
	c := &Client{Role: DM, Account: "dm", Send: make(chan []byte, 8), Done: make(chan struct{})}
	if ok, reason := h.Join("c", "dm", 0, r, c); !ok {
		t.Fatalf("join: %q", reason)
	}
	r.Leave(c)
	<-s.saving
	return r
}

// A join that races the last leave lands in a fresh room instead of failing with "room closed".
func TestJoinLiveRetriesWhenRoomCloses(t *testing.T) {
	s := newBlockingStore()
	h := NewHub(s)
	old := roomShuttingDown(t, h, s)
	type joinResult struct {
		r      *Room
		ok     bool
		reason string
	}
	got := make(chan joinResult, 1)
	go func() {
		c := &Client{Role: Player, Account: "p", Send: make(chan []byte, 8), Done: make(chan struct{})}
		r, ok, reason := h.JoinLive(context.Background(), "c", "p", 0, c)
		got <- joinResult{r, ok, reason}
	}()
	time.Sleep(50 * time.Millisecond) // let the first join attempt reach the old room before it closes
	close(s.release)
	select {
	case res := <-got:
		if !res.ok || res.reason != "" || res.r == nil || res.r == old {
			t.Fatalf("JoinLive: ok=%v reason=%q fresh=%v", res.ok, res.reason, res.r != old)
		}
	case <-time.After(5 * time.Second):
		t.Fatal("JoinLive did not return")
	}
}

// A roll commit that races the last leave runs once, in a fresh room.
func TestDoRetriesWhenRoomCloses(t *testing.T) {
	s := newBlockingStore()
	h := NewHub(s)
	old := roomShuttingDown(t, h, s)
	var calls atomic.Int32
	var used *Room
	done := make(chan error, 1)
	go func() {
		done <- h.Do(context.Background(), "c", func(r *Room) error {
			used = r
			_, err := r.CommitRoll(context.Background(), func(context.Context) (DiceRoll, error) {
				calls.Add(1)
				return DiceRoll{ID: "roll"}, nil
			})
			return err
		})
	}()
	time.Sleep(50 * time.Millisecond) // let the first attempt reach the old room before it closes
	close(s.release)
	select {
	case err := <-done:
		if err != nil || calls.Load() != 1 || used == old {
			t.Fatalf("Do: err=%v calls=%d fresh=%v", err, calls.Load(), used != old)
		}
	case <-time.After(5 * time.Second):
		t.Fatal("Do did not return")
	}
}
