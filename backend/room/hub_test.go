package room

import (
	"context"
	"errors"
	"sync"
	"testing"
	"testing/synctest"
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

// roomShuttingDown returns while the room saves after the last client leaves.
func roomShuttingDown(t *testing.T) (*Hub, *Room, func()) {
	t.Helper()
	s := newBlockingStore()
	h := NewHub(s)
	release := sync.OnceFunc(func() { close(s.release) })
	t.Cleanup(h.Shutdown)
	t.Cleanup(release)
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
	return h, r, release
}

// A join that races the last leave lands in a fresh room instead of failing with "room closed".
func TestJoinLiveRetriesWhenRoomCloses(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		h, old, release := roomShuttingDown(t)
		var r *Room
		var ok bool
		var reason string
		go func() {
			c := &Client{Role: Player, Account: "p", Send: make(chan []byte, 8), Done: make(chan struct{})}
			r, ok, reason = h.JoinLive(context.Background(), "c", "p", 0, c)
		}()
		synctest.Wait()
		if len(old.requests) != 1 {
			t.Fatal("first join did not reach the closing room")
		}
		release()
		synctest.Wait()
		if !ok || reason != "" || r == nil || r == old {
			t.Fatalf("JoinLive: ok=%v reason=%q fresh=%v", ok, reason, r != nil && r != old)
		}
	})
}

// A roll commit that races the last leave runs once, in a fresh room.
func TestDoRetriesWhenRoomCloses(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		h, old, release := roomShuttingDown(t)
		var calls int
		var used *Room
		var err error
		go func() {
			err = h.Do(context.Background(), "c", func(r *Room) error {
				used = r
				_, err := r.CommitRoll(context.Background(), func(context.Context) (DiceRoll, error) {
					calls++
					return DiceRoll{ID: "roll"}, nil
				})
				return err
			})
		}()
		synctest.Wait()
		if len(old.requests) != 1 {
			t.Fatal("first roll did not reach the closing room")
		}
		release()
		synctest.Wait()
		if err != nil || calls != 1 || used == nil || used == old {
			t.Fatalf("Do: err=%v calls=%d fresh=%v", err, calls, used != nil && used != old)
		}
	})
}

func TestGetRejectsRoomsAfterShutdown(t *testing.T) {
	s := newBlockingStore()
	close(s.release)
	h := NewHub(s)
	h.Shutdown()
	if _, err := h.Get(t.Context(), "c"); !errors.Is(err, ErrRoomClosed) {
		t.Fatalf("Get after shutdown: %v", err)
	}
}
