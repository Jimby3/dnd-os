package room

import (
	"context"
	"encoding/json"
	"errors"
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
type AssetStore interface {
	ResolveAsset(context.Context, string, string, string) (string, string, error)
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
					r.send(req.client, map[string]any{"type": "error", "for": req.msg.Type, "error": "permission denied: " + capability})
					continue
				}
			}
			if req.msg.Type == "dice.roll" {
				r.roll(req.client, *req.msg, clients)
				continue
			}
			if req.msg.Type == "sync" {
				if _, err := Apply(&r.state, req.client.Role, req.client.Account, *req.msg); err != nil {
					r.send(req.client, map[string]any{"type": "error", "for": req.msg.Type, "error": err.Error()})
					continue
				}
				r.snapshot(req.client)
				continue
			}
			resolved, err := r.resolveAsset(req.client, req.msg)
			if err != nil {
				r.send(req.client, map[string]any{"type": "error", "for": req.msg.Type, "error": err.Error()})
				continue
			}
			event, err := Apply(&r.state, req.client.Role, req.client.Account, *req.msg)
			if err != nil {
				r.send(req.client, map[string]any{"type": "error", "for": req.msg.Type, "error": err.Error()})
				continue
			}
			for c := range clients {
				if c.Role == Player {
					_, explored := r.state.visibleCells(c.Account)
					r.state.Explored[c.Account] = explored
				}
			}
			if resolved {
				// The image endpoint checks saved room state, so players need it saved now.
				_ = r.save()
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
				} else if c.Role == Player && changesView(event.Type) {
					state := r.state.ForAccount(Player, c.Account)
					payload, _ := json.Marshal(map[string]any{"map": state.Map, "tokens": state.Tokens, "visibility": state.Visibility, "exploration": state.Exploration, "walls": state.Walls, "fog": state.Fog})
					out = Event{Rev: event.Rev, Type: "view.set", Payload: payload}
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
func stringsHas(s, p string) bool { return len(s) >= len(p) && s[:len(p)] == p }
func (r *Room) roll(client *Client, msg Message, clients map[*Client]bool) {
	errorReply := func(message string) {
		r.send(client, map[string]any{"type": "error", "for": msg.Type, "error": message})
	}
	var payload struct {
		Expression string `json:"expression"`
	}
	if json.Unmarshal(msg.Payload, &payload) != nil || strings.TrimSpace(payload.Expression) == "" {
		errorReply("invalid dice expression")
		return
	}
	roll, err := RollDice(payload.Expression)
	if err != nil {
		errorReply(err.Error())
		return
	}
	if client.Account == "" || strings.TrimSpace(client.DisplayName) == "" {
		errorReply("roller identity is unavailable")
		return
	}
	store, ok := r.store.(DiceStore)
	if !ok {
		errorReply("dice storage is unavailable")
		return
	}
	roll.RollerAccountID = client.Account
	roll.RollerName = client.DisplayName
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	saved, err := store.SaveDiceRoll(ctx, r.id, roll)
	cancel()
	if err != nil {
		errorReply("could not save dice roll")
		return
	}
	r.rolls = append(r.rolls, saved)
	if len(r.rolls) > 50 {
		r.rolls = append([]DiceRoll{}, r.rolls[len(r.rolls)-50:]...)
	}
	for c := range clients {
		r.send(c, map[string]any{"type": "dice.roll", "roll": saved})
	}
}
func (r *Room) snapshot(c *Client) {
	state := r.state.ForAccount(c.Role, c.Account)
	snapshot := map[string]any{"type": "snapshot", "state": state, "rolls": r.rolls}
	if c.Role == Player {
		snapshot["perms"] = r.perms.Effective(c.Account)
	}
	b, _ := json.Marshal(snapshot)
	r.sendBytes(c, b)
}

// changesView reports whether an event can change what a player sees through fog and walls.
func changesView(t string) bool {
	return stringsHas(t, "token.") || stringsHas(t, "wall.") || stringsHas(t, "fog.") || t == "map.set"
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
func (r *Room) save() error {
	if r.store == nil {
		return nil
	}
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	return r.store.SaveRoom(ctx, r.id, r.state)
}

// resolveAsset replaces a client asset_id with the image URL the server checked.
func (r *Room) resolveAsset(c *Client, m *Message) (bool, error) {
	want, ok := map[string]string{"asset.add": "", "map.set": "map", "token.add": "token"}[m.Type]
	if !ok {
		return false, nil
	}
	var p map[string]any
	if json.Unmarshal(m.Payload, &p) != nil {
		return false, nil
	}
	id, _ := p["asset_id"].(string)
	if id == "" {
		if m.Type == "asset.add" {
			return false, errors.New("invalid asset placement")
		}
		return false, nil
	}
	assets, ok := r.store.(AssetStore)
	if !ok {
		return false, errors.New("asset storage unavailable")
	}
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	image, kind, err := assets.ResolveAsset(ctx, r.id, c.Account, id)
	cancel()
	if err != nil || want != "" && kind != want || want == "" && kind != "effect" && kind != "prop" {
		return false, errors.New("asset not allowed here")
	}
	if m.Type == "map.set" {
		p["url"] = image
	} else {
		p["image"] = image
	}
	if m.Type == "asset.add" {
		p["kind"] = kind
	}
	m.Payload, _ = json.Marshal(p)
	return true, nil
}
