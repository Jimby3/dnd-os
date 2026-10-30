package room

import (
	"context"
	"sync"
)

type Loader interface {
	LoadRoom(context.Context, string) (State, error)
	SaveRoom(context.Context, string, State) error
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
	r := New(id, state, h.store)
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
