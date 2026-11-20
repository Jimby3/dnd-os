package room

import (
	"context"
	"errors"
	"sync"
	"time"
)

type Loader interface {
	LoadRoom(context.Context, string) (State, error)
	SaveRoom(context.Context, string, State) error
}
type DiceLoader interface {
	LoadRecentDiceRolls(context.Context, string) ([]DiceRoll, error)
}
type PermsLoader interface {
	LoadPerms(context.Context, string) (Perms, error)
}
type Hub struct {
	mu          sync.Mutex
	rooms       map[string]*Room
	revocations map[string]map[string]revocation
	store       Loader
	ctx         context.Context
	stop        context.CancelFunc
}
type revocation struct {
	version uint64
	reason  string
}

func NewHub(store Loader) *Hub {
	ctx, stop := context.WithCancel(context.Background())
	return &Hub{rooms: map[string]*Room{}, revocations: map[string]map[string]revocation{}, store: store, ctx: ctx, stop: stop}
}

// Shutdown stops every room, which saves its state first. It waits up to 10 seconds.
func (h *Hub) Shutdown() {
	h.stop()
	h.mu.Lock()
	rooms := make([]*Room, 0, len(h.rooms))
	for _, r := range h.rooms {
		rooms = append(rooms, r)
	}
	h.mu.Unlock()
	deadline := time.After(10 * time.Second)
	for _, r := range rooms {
		select {
		case <-r.done:
		case <-deadline:
			return
		}
	}
}
func (h *Hub) Get(ctx context.Context, id string) (*Room, error) {
	h.mu.Lock()
	defer h.mu.Unlock()
	if h.ctx.Err() != nil {
		return nil, ErrRoomClosed
	}
	if r := h.rooms[id]; r != nil && !r.closed() {
		return r, nil
	}
	state, err := h.store.LoadRoom(ctx, id)
	if err != nil {
		return nil, err
	}
	var rolls []DiceRoll
	if loader, ok := h.store.(DiceLoader); ok {
		rolls, err = loader.LoadRecentDiceRolls(ctx, id)
		if err != nil {
			return nil, err
		}
	}
	var perms Perms
	if loader, ok := h.store.(PermsLoader); ok {
		perms, err = loader.LoadPerms(ctx, id)
		if err != nil {
			return nil, err
		}
	}
	r := NewWithRolls(id, state, rolls, perms, h.store)
	h.rooms[id] = r
	go func() {
		r.Run(h.ctx)
		h.mu.Lock()
		if h.rooms[id] == r {
			delete(h.rooms, id)
		}
		h.mu.Unlock()
	}()
	return r, nil
}

func (h *Hub) SetPerms(id string, perms Perms) {
	h.mu.Lock()
	r := h.rooms[id]
	h.mu.Unlock()
	if r != nil {
		r.SetPerms(perms)
	}
}

// Notify sends a data-free event to clients in a loaded room.
func (h *Hub) Notify(id, eventType string) {
	h.mu.Lock()
	r := h.rooms[id]
	h.mu.Unlock()
	if r != nil {
		r.Notify(eventType)
	}
}

// Revoke closes every socket of an account in a loaded room.
func (h *Hub) Revoke(id, account, reason string) {
	h.mu.Lock()
	defer h.mu.Unlock()
	if h.revocations[id] == nil {
		h.revocations[id] = map[string]revocation{}
	}
	previous := h.revocations[id][account]
	h.revocations[id][account] = revocation{previous.version + 1, reason}
	r := h.rooms[id]
	if r != nil {
		r.Revoke(account, reason)
	}
}

// Generation marks the membership state seen before a socket checks its role.
func (h *Hub) Generation(id, account string) uint64 {
	h.mu.Lock()
	defer h.mu.Unlock()
	return h.revocations[id][account].version
}

// Join rejects a role checked before a member change. The lock orders the join and revoke requests.
func (h *Hub) Join(id, account string, generation uint64, r *Room, c *Client) (bool, string) {
	h.mu.Lock()
	defer h.mu.Unlock()
	if change := h.revocations[id][account]; change.version != generation {
		return false, change.reason
	}
	return r.Join(c), ""
}

// liveTries limits the attempts when a room closes during a request.
const liveTries = 3

// JoinLive joins c to the live room. If the room closes before the join, it gets a fresh room and tries again.
func (h *Hub) JoinLive(ctx context.Context, id, account string, generation uint64, c *Client) (*Room, bool, string) {
	for range liveTries {
		r, err := h.Get(ctx, id)
		if err != nil {
			return nil, false, ""
		}
		if ok, reason := h.Join(id, account, generation, r, c); ok || reason != "" {
			return r, ok, reason
		}
	}
	return nil, false, ""
}

// Do runs fn on the live room. If the room closes before fn's request runs, it gets a fresh room and tries again.
func (h *Hub) Do(ctx context.Context, id string, fn func(*Room) error) error {
	var err error
	for range liveTries {
		var r *Room
		if r, err = h.Get(ctx, id); err != nil {
			return err
		}
		if err = fn(r); !errors.Is(err, ErrRoomClosed) {
			return err
		}
	}
	return err
}

// Online lists the accounts with a live socket in a loaded room.
func (h *Hub) Online(id string) []string {
	h.mu.Lock()
	r := h.rooms[id]
	h.mu.Unlock()
	if r == nil {
		return nil
	}
	return r.Online()
}

func (r *Room) closed() bool {
	select {
	case <-r.done:
		return true
	default:
		return false
	}
}
