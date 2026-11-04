package room

import (
	"context"
	"encoding/json"
	"strings"
	"sync"
	"time"
)

type Client struct {
	Role        Role
	Account     string
	DisplayName string
	Send        chan []byte
	Done        chan struct{}
	once        sync.Once
}
type request struct {
	client *Client
	msg    *Message
	perms  *Perms
	remove bool
}
type Room struct {
	id       string
	state    State
	rolls    []DiceRoll
	perms    Perms
	store    Store
	requests chan request
	done     chan struct{}
}
type Store interface {
	SaveRoom(context.Context, string, State) error
}
type DiceStore interface {
	SaveDiceRoll(context.Context, string, DiceRoll) (DiceRoll, error)
}
type DiceHistoryStore interface {
	// LoadDiceHistory returns up to limit rolls older than the roll `before`, newest first.
	LoadDiceHistory(ctx context.Context, campaignID, before string, includeHidden bool, limit int) ([]DiceRoll, error)
}

func New(id string, state State, store Store) *Room {
	return &Room{id: id, state: state, store: store, requests: make(chan request, 128), done: make(chan struct{})}
}
func NewWithRolls(id string, state State, rolls []DiceRoll, perms Perms, store Store) *Room {
	r := New(id, state, store)
	r.rolls = append([]DiceRoll{}, rolls...)
	r.perms = perms
	return r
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
			if req.perms != nil {
				r.perms = *req.perms
				for c := range clients {
					if c.Role == Player {
						r.send(c, map[string]any{"type": "perms", "perms": r.perms.Effective(c.Account)})
					}
				}
				continue
			}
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
			if req.client.Role == Player {
				capability := capabilityFor(req.msg.Type)
				if capability != "" && !r.perms.Allowed(req.client.Account, capability) {
					r.send(req.client, map[string]any{"type": "error", "error": "permission denied: " + capability})
					continue
				}
			}
			if req.msg.Type == "dice.roll" {
				r.roll(req.client, *req.msg, clients)
				continue
			}
			if req.msg.Type == "dice.history" {
				r.history(req.client, *req.msg)
				continue
			}
			if req.msg.Type == "sync" {
				if _, err := Apply(&r.state, req.client.Role, req.client.Account, *req.msg); err != nil {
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
			event, err := Apply(&r.state, req.client.Role, req.client.Account, *req.msg)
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
				if stringsHas(event.Type, "combat.") {
					b, _ := json.Marshal(r.state.Combat.For(c.Role))
					out = Event{Rev: event.Rev, Type: "combat.set", Payload: b}
				} else if c.Role == Player {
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
func (r *Room) roll(client *Client, msg Message, clients map[*Client]bool) {
	var payload struct {
		Expression string          `json:"expression"`
		Mode       string          `json:"mode"`
		Hidden     bool            `json:"hidden"`
		Faces      []int           `json:"faces"`
		Throws     json.RawMessage `json:"throws"`
	}
	if json.Unmarshal(msg.Payload, &payload) != nil || strings.TrimSpace(payload.Expression) == "" {
		r.send(client, map[string]any{"type": "error", "error": "invalid dice expression"})
		return
	}
	if payload.Hidden && client.Role != DM {
		r.send(client, map[string]any{"type": "error", "error": "only the DM can roll privately"})
		return
	}
	roll, err := ValidateRoll(payload.Expression, payload.Mode, payload.Faces, payload.Throws)
	if err != nil {
		r.send(client, map[string]any{"type": "error", "error": err.Error()})
		return
	}
	if client.Account == "" || strings.TrimSpace(client.DisplayName) == "" {
		r.send(client, map[string]any{"type": "error", "error": "roller identity is unavailable"})
		return
	}
	store, ok := r.store.(DiceStore)
	if !ok {
		r.send(client, map[string]any{"type": "error", "error": "dice storage is unavailable"})
		return
	}
	roll.RollerAccountID = client.Account
	roll.RollerName = client.DisplayName
	roll.Hidden = payload.Hidden
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	saved, err := store.SaveDiceRoll(ctx, r.id, roll)
	cancel()
	if err != nil {
		r.send(client, map[string]any{"type": "error", "error": "could not save dice roll"})
		return
	}
	r.rolls = append(r.rolls, saved)
	if len(r.rolls) > 50 {
		r.rolls = append([]DiceRoll{}, r.rolls[len(r.rolls)-50:]...)
	}
	for c := range clients {
		switch {
		case !saved.Hidden || c.Role == DM:
			r.send(c, map[string]any{"type": "dice.roll", "roll": saved})
		default:
			r.send(c, map[string]any{"type": "dice.secret", "roller_name": saved.RollerName})
		}
	}
}

// visibleRolls drops hidden rolls for anyone but the DM.
func visibleRolls(rolls []DiceRoll, role Role) []DiceRoll {
	if role == DM {
		return rolls
	}
	out := make([]DiceRoll, 0, len(rolls))
	for _, roll := range rolls {
		if !roll.Hidden {
			out = append(out, roll)
		}
	}
	return out
}

const historyPage = 50

func (r *Room) history(client *Client, msg Message) {
	var payload struct {
		Before string `json:"before"`
	}
	if json.Unmarshal(msg.Payload, &payload) != nil || payload.Before == "" {
		r.send(client, map[string]any{"type": "error", "error": "dice.history needs before"})
		return
	}
	store, ok := r.store.(DiceHistoryStore)
	if !ok {
		r.send(client, map[string]any{"type": "error", "error": "dice history is unavailable"})
		return
	}
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	rolls, err := store.LoadDiceHistory(ctx, r.id, payload.Before, client.Role == DM, historyPage+1)
	cancel()
	if err != nil {
		r.send(client, map[string]any{"type": "error", "error": "could not load dice history"})
		return
	}
	more := len(rolls) > historyPage
	if more {
		rolls = rolls[:historyPage]
	}
	// The store returns newest first. Clients expect oldest first.
	for i, j := 0, len(rolls)-1; i < j; i, j = i+1, j-1 {
		rolls[i], rolls[j] = rolls[j], rolls[i]
	}
	if rolls == nil {
		rolls = []DiceRoll{}
	}
	r.send(client, map[string]any{"type": "dice.history", "rolls": rolls, "more": more})
}
func (r *Room) snapshot(c *Client) {
	state := r.state.For(c.Role)
	snapshot := map[string]any{"type": "snapshot", "state": state, "rolls": visibleRolls(r.rolls, c.Role), "more_rolls": len(r.rolls) >= historyPage}
	if c.Role == Player {
		snapshot["perms"] = r.perms.Effective(c.Account)
	}
	b, _ := json.Marshal(snapshot)
	r.sendBytes(c, b)
}
func capabilityFor(messageType string) string {
	switch {
	case messageType == CapTokenMove:
		return CapTokenMove
	case messageType == CapDiceRoll:
		return CapDiceRoll
	case stringsHas(messageType, "combat."):
		return CapCombat
	default:
		return ""
	}
}

func (r *Room) SetPerms(perms Perms) bool {
	select {
	case r.requests <- request{perms: &perms}:
		return true
	case <-r.done:
		return false
	}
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
