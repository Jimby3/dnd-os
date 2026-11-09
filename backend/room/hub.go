package room

import (
	"context"
	"sync"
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
	mu    sync.Mutex
	rooms map[string]*Room
	store Loader
}

func NewHub(store Loader) *Hub { return &Hub{rooms: map[string]*Room{}, store: store} }
func (h *Hub) Get(ctx context.Context, id string) (*Room, error) {
	h.mu.Lock()
	defer h.mu.Unlock()
	if r := h.rooms[id]; r != nil {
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
		r.Run(context.Background())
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
