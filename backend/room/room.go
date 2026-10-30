package room

import (
	"context"
	"encoding/json"
	"sync"
	"time"
)

type Client struct {
	Role Role
	Send chan []byte
	Done chan struct{}
	once sync.Once
}
type request struct {
	client *Client
	msg    *Message
	remove bool
}
type Room struct {
	id       string
	state    State
	store    Store
	requests chan request
	done     chan struct{}
}
type Store interface {
	SaveRoom(context.Context, string, State) error
}

func New(id string, state State, store Store) *Room {
	return &Room{id: id, state: state, store: store, requests: make(chan request, 128), done: make(chan struct{})}
}
func (r *Room) Run(ctx context.Context) {
	defer close(r.done)
	clients := map[*Client]bool{}
	timer := time.NewTimer(time.Hour)
	if !timer.Stop() {
		<-timer.C
	}
	dirty := false
	for {
		select {
		case <-ctx.Done():
			r.save()
			for c := range clients {
				close(c.Send)
				c.once.Do(func() { close(c.Done) })
			}
			return
		case req := <-r.requests:
			if req.remove {
				if clients[req.client] {
					delete(clients, req.client)
					close(req.client.Send)
					req.client.once.Do(func() { close(req.client.Done) })
				}
				if len(clients) == 0 {
					r.save()
					return
				}
				continue
			}
			if req.msg == nil {
				clients[req.client] = true
				r.snapshot(req.client)
				continue
			}
			if req.msg.Type == "sync" {
				if _, err := Apply(&r.state, req.client.Role, *req.msg); err != nil {
					r.send(req.client, map[string]any{"type": "error", "error": err.Error()})
					continue
				}
				r.snapshot(req.client)
				continue
			}
			before := r.state
			before.Tokens = make(map[string]Token, len(r.state.Tokens))
			for id, token := range r.state.Tokens {
				before.Tokens[id] = token
			}
			event, err := Apply(&r.state, req.client.Role, *req.msg)
			if err != nil {
				r.send(req.client, map[string]any{"type": "error", "error": err.Error()})
				continue
			}
			dirty = true
			if !timer.Stop() {
				select {
				case <-timer.C:
				default:
				}
			}
			timer.Reset(time.Second)
			for c := range clients {
				out := event
				if c.Role == Player {
					out = filterEvent(event, before, r.state)
				}
				if out.Type != "" {
					r.send(c, map[string]any{"type": "event", "rev": out.Rev, "change": map[string]any{"type": out.Type, "payload": out.Payload}})
				}
			}
		case <-timer.C:
			if dirty {
				r.save()
				dirty = false
			}
		}
	}
}
func filterEvent(e Event, before, after State) Event {
	var p map[string]json.RawMessage
	_ = json.Unmarshal(e.Payload, &p)
	if stringsHas(e.Type, "token.") {
		var id string
		_ = json.Unmarshal(p["id"], &id)
		var token Token
		if e.Type == "token.add" {
			_ = json.Unmarshal(e.Payload, &token)
			id = token.ID
		}
		old, was := before.Tokens[id]
		now, is := after.Tokens[id]
		if was && old.Hidden {
			if is && !now.Hidden {
				b, _ := json.Marshal(now)
				return Event{Rev: e.Rev, Type: "token.add", Payload: b}
			}
			return Event{}
		}
		if is && now.Hidden {
			b, _ := json.Marshal(map[string]string{"id": id})
			return Event{Rev: e.Rev, Type: "token.remove", Payload: b}
		}
	}
	return e
}
func stringsHas(s, p string) bool { return len(s) >= len(p) && s[:len(p)] == p }
func (r *Room) snapshot(c *Client) {
	state := r.state.For(c.Role)
	b, _ := json.Marshal(map[string]any{"type": "snapshot", "state": state})
	r.sendBytes(c, b)
}
func (r *Room) send(c *Client, v any) { b, _ := json.Marshal(v); r.sendBytes(c, b) }
func (r *Room) sendBytes(c *Client, b []byte) {
	select {
	case c.Send <- b:
	default:
		c.once.Do(func() { close(c.Done) })
		deleteClient := request{client: c, remove: true}
		select {
		case r.requests <- deleteClient:
		default:
		}
	}
}
func (r *Room) Join(c *Client) bool {
	select {
	case r.requests <- request{client: c}:
		return true
	case <-r.done:
		return false
	}
}
func (r *Room) Leave(c *Client) {
	select {
	case r.requests <- request{client: c, remove: true}:
	case <-r.done:
	}
}
func (r *Room) Submit(c *Client, m Message) bool {
	select {
	case r.requests <- request{client: c, msg: &m}:
		return true
	case <-r.done:
		return false
	}
}
func (r *Room) save() {
	if r.store != nil {
		ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		_ = r.store.SaveRoom(ctx, r.id, r.state)
	}
}
