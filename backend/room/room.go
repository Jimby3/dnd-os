package room

import (
	"context"
	"encoding/json"
	"errors"
	"log"
	"strconv"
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
	CloseReason string // set by the room before Done closes; ServeClient sends it as the close reason
	once        sync.Once
	tokens      float64 // message bucket; only the room loop touches it
	refilled    time.Time
	limited     bool // a rate error was sent since the last allowed message
}

const (
	msgBurst     = 80
	msgPerSecond = 40 // a measure drag sends 25 per second
)

// allow takes one message from the client's bucket. A new client starts with a full bucket.
func (c *Client) allow(now time.Time) bool {
	c.tokens = min(msgBurst, c.tokens+now.Sub(c.refilled).Seconds()*msgPerSecond)
	c.refilled = now
	if c.tokens < 1 {
		return false
	}
	c.tokens--
	return true
}

type request struct {
	client *Client
	msg    *Message
	perms  *Perms
	scene  *sceneRequest
	remove bool
	notify string
	revoke *revoke
	online chan []string
	joined chan bool
	commit *commitRequest
}
type commitRequest struct {
	ctx    context.Context
	fn     func(context.Context) (DiceRoll, error)
	result chan commitResult
}
type commitResult struct {
	roll DiceRoll
	err  error
}
type revoke struct{ account, reason string }

var ErrSceneExists = errors.New("a scene with this name already exists")

type SceneStore interface {
	ActiveScene(context.Context, string) (string, error)
	CreateScene(context.Context, string, string, State) (Scene, error)
	LoadScene(context.Context, string, string) (State, error)
	// SwitchScene saves the outgoing table, sets the active scene, and saves the live table in one commit.
	SwitchScene(ctx context.Context, campaignID, from string, saved State, to string, live State) error
}
type Scene struct {
	ID        string    `json:"id"`
	Name      string    `json:"name"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
	MapURL    string    `json:"map_url,omitempty"`
	Active    bool      `json:"active"`
}
type sceneRequest struct {
	action, id, name string
	result           chan sceneResult
}
type sceneResult struct {
	value any
	err   error
}
type Room struct {
	id             string
	state          State
	rolls          []DiceRoll
	chatMessages   []ChatMessage
	perms          Perms
	measurements   map[*Client]Measurement
	measurementSeq uint64
	pointers       map[*Client]Pointer
	pointerSeq     uint64
	pointerAt      map[*Client]time.Time
	store          Store
	requests       chan request
	done           chan struct{}
}
type Store interface {
	SaveRoom(context.Context, string, State) error
}
type DiceStore interface {
	SaveDiceRoll(context.Context, string, DiceRoll) (DiceRoll, error)
}
type AssetStore interface {
	ResolveAsset(context.Context, string, string, string) (string, string, [][4]float64, error)
}
type DiceHistoryStore interface {
	// LoadDiceHistory returns up to limit rolls older than the roll `before`, newest first.
	LoadDiceHistory(ctx context.Context, campaignID, before string, includeHidden bool, limit int) ([]DiceRoll, error)
}

func New(id string, state State, store Store) *Room {
	return &Room{id: id, state: state, store: store, requests: make(chan request, 128), done: make(chan struct{}), measurements: map[*Client]Measurement{}, pointers: map[*Client]Pointer{}, pointerAt: map[*Client]time.Time{}}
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
			if err := r.save(); err != nil {
				log.Printf("room %s save: %v", r.id, err)
			}
			for c := range clients {
				close(c.Send)
				c.once.Do(func() { close(c.Done) })
			}
			return
		case req := <-r.requests:
			if req.scene != nil {
				r.handleScene(req.scene, clients)
				continue
			}
			if req.commit != nil {
				ctx, cancel := context.WithTimeout(req.commit.ctx, 5*time.Second)
				saved, err := req.commit.fn(ctx)
				cancel()
				if err == nil {
					r.publishRoll(saved, clients)
				}
				req.commit.result <- commitResult{saved, err}
				if len(clients) == 0 {
					timer.Reset(time.Minute)
				}
				continue
			}
			if req.notify != "" {
				for c := range clients {
					r.send(c, map[string]any{"type": req.notify})
				}
				continue
			}
			if req.perms != nil {
				r.perms = *req.perms
				for c := range clients {
					if c.Role == Player {
						if !r.perms.Allowed(c.Account, CapMapPointer) {
							r.clearPointer(c, clients, nil)
						}
						r.send(c, map[string]any{"type": "perms", "perms": r.perms.Effective(c.Account)})
					}
				}
				continue
			}
			if req.online != nil {
				seen := map[string]bool{}
				ids := []string{}
				for c := range clients {
					if !seen[c.Account] {
						seen[c.Account] = true
						ids = append(ids, c.Account)
					}
				}
				req.online <- ids
				continue
			}
			if req.revoke != nil {
				dropped := false
				for c := range clients {
					if c.Account == req.revoke.account {
						c.CloseReason = req.revoke.reason
						r.dropClient(c, clients)
						dropped = true
					}
				}
				if !dropped {
					continue // an empty room may hold a pending join; do not stop it
				}
			}
			if req.remove || req.revoke != nil {
				if req.remove && clients[req.client] {
					r.dropClient(req.client, clients)
				}
				if len(clients) == 0 {
					if err := r.save(); err != nil {
						log.Printf("room %s save: %v", r.id, err)
					}
					return
				}
				continue
			}
			if req.msg == nil {
				clients[req.client] = true
				if req.joined != nil {
					req.joined <- true
				}
				r.snapshot(req.client)
				for _, measurement := range r.measurements {
					r.send(req.client, map[string]any{"type": "measure.set", "measurement": measurement})
				}
				for _, pointer := range r.pointers {
					r.send(req.client, map[string]any{"type": "pointer.set", "pointer": pointer})
				}
				continue
			}
			if !clients[req.client] {
				continue // ignore messages queued by a revoked or disconnected client
			}
			switch req.msg.Type {
			case "pointer.set", "sync": // pointer.set has its own limit; sync reads memory only. History reads query the database, so they count.
			default:
				if !req.client.allow(time.Now()) {
					// One error per limited run, so a flood cannot fill Send and drop the client.
					if !req.client.limited {
						req.client.limited = true
						r.send(req.client, map[string]any{"type": "error", "for": req.msg.Type, "error": "rate limited"})
					}
					continue
				}
				req.client.limited = false
			}
			if req.client.Role == Player {
				capability := capabilityFor(req.msg.Type)
				if req.msg.Type == "chat.send" {
					_, to, err := DecodeChatSend(*req.msg, req.client.Account)
					if err != nil {
						r.send(req.client, map[string]any{"type": "error", "for": req.msg.Type, "error": err.Error()})
						continue
					}
					capability = CapChat
					if len(to) > 0 {
						capability = CapChatPrivate
					}
				}
				if capability != "" && !r.perms.Allowed(req.client.Account, capability) {
					r.send(req.client, map[string]any{"type": "error", "for": req.msg.Type, "error": "permission denied: " + capability})
					continue
				}
			}
			if req.msg.Type == "measure.set" {
				id := strconv.FormatUint(r.measurementSeq+1, 10)
				if active, ok := r.measurements[req.client]; ok {
					id = active.ID
				}
				measurement, err := decodeMeasurement(*req.msg, req.client.DisplayName, r.state.Map, id)
				if err != nil {
					r.send(req.client, map[string]any{"type": "error", "for": req.msg.Type, "error": err.Error()})
					continue
				}
				if _, active := r.measurements[req.client]; !active {
					r.measurementSeq++
				}
				r.measurements[req.client] = measurement
				for c := range clients {
					r.send(c, map[string]any{"type": "measure.set", "measurement": measurement})
				}
				continue
			}
			if req.msg.Type == "pointer.set" {
				now := time.Now()
				if pointerRateLimited(r.pointerAt[req.client], now) {
					continue
				}
				id := strconv.FormatUint(r.pointerSeq+1, 10)
				if active, ok := r.pointers[req.client]; ok {
					id = active.ID
				}
				pointer, err := decodePointer(*req.msg, r.state.Map, id, req.client.Account, req.client.DisplayName, req.client.Role)
				if err != nil {
					r.send(req.client, map[string]any{"type": "error", "for": req.msg.Type, "error": err.Error()})
					continue
				}
				if _, active := r.pointers[req.client]; !active {
					r.pointerSeq++
				}
				r.pointers[req.client] = pointer
				r.pointerAt[req.client] = now
				for c := range clients {
					if c != req.client {
						r.send(c, map[string]any{"type": "pointer.set", "pointer": pointer})
					}
				}
				continue
			}
			if req.msg.Type == "pointer.ping" {
				ping, err := decodePing(*req.msg, r.state.Map, req.client.Role)
				if err != nil {
					r.send(req.client, map[string]any{"type": "error", "for": req.msg.Type, "error": err.Error()})
					continue
				}
				for c := range clients {
					r.send(c, map[string]any{"type": "pointer.ping", "account": req.client.Account, "name": req.client.DisplayName, "x": ping.X, "y": ping.Y, "focus": ping.Focus})
				}
				continue
			}
			if req.msg.Type == "pointer.clear" {
				var payload map[string]json.RawMessage
				if json.Unmarshal(req.msg.Payload, &payload) != nil || len(payload) != 0 {
					r.send(req.client, map[string]any{"type": "error", "for": req.msg.Type, "error": "pointer.clear takes no payload"})
					continue
				}
				r.clearPointer(req.client, clients, req.client)
				continue
			}
			if req.msg.Type == "measure.clear" {
				var payload map[string]json.RawMessage
				if json.Unmarshal(req.msg.Payload, &payload) != nil || len(payload) != 0 {
					r.send(req.client, map[string]any{"type": "error", "for": req.msg.Type, "error": "measure.clear takes no payload"})
					continue
				}
				r.clearMeasurement(req.client, clients)
				continue
			}
			if req.msg.Type == "dice.roll" {
				r.roll(req.client, *req.msg, clients)
				continue
			}
			if req.msg.Type == "dice.history" {
				r.history(req.client, *req.msg)
				continue
			}
			if req.msg.Type == "chat.send" {
				r.chat(req.client, *req.msg, clients)
				continue
			}
			if req.msg.Type == "chat.history" {
				r.chatHistory(req.client, *req.msg)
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
				if err := r.save(); err != nil {
					log.Printf("room %s save: %v", r.id, err)
				}
			}
			if event.Type == "map.set" {
				for client := range r.measurements {
					r.clearMeasurement(client, clients)
				}
				for client := range r.pointers {
					r.clearPointer(client, clients, nil)
				}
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
					view := map[string]any{"map": state.Map, "tokens": state.Tokens, "visibility": state.Visibility, "exploration": state.Exploration, "assets": state.Assets, "fog": state.Fog}
					if event.Type == "map.set" {
						view["drawings"] = state.Drawings
					}
					payload, _ := json.Marshal(view)
					out = Event{Rev: event.Rev, Type: "view.set", Payload: payload}
				}
				if out.Type != "" {
					r.send(c, map[string]any{"type": "event", "rev": out.Rev, "change": map[string]any{"type": out.Type, "payload": out.Payload}})
				}
			}
		case <-timer.C:
			if !dirty && len(clients) == 0 {
				return
			}
			if dirty {
				if err := r.save(); err != nil {
					log.Printf("room %s save: %v", r.id, err)
					timer.Reset(5 * time.Second)
				} else {
					dirty = false
				}
			}
		}
	}
}

// ErrRoomClosed means the room loop stopped before it handled the request. The caller can get a fresh room and retry.
var ErrRoomClosed = errors.New("room is closed")

// Scene runs a scene action inside the room loop. Actions: "create" (blank scene, then switch) and "switch".
func (r *Room) Scene(ctx context.Context, action, id, name string) (any, error) {
	req := &sceneRequest{action: action, id: id, name: name, result: make(chan sceneResult, 1)}
	select {
	case r.requests <- request{scene: req}:
	case <-ctx.Done():
		return nil, ctx.Err()
	case <-r.done:
		return nil, ErrRoomClosed
	}
	select {
	case result := <-req.result:
		return result.value, result.err
	case <-ctx.Done():
		return nil, ctx.Err()
	case <-r.done:
		// The room can close after sending the result.
		select {
		case result := <-req.result:
			return result.value, result.err
		default:
			return nil, ErrRoomClosed
		}
	}
}

// CommitRoll runs fn inside the room loop and publishes the roll it saves.
// fn commits a roll to history. A failed fn publishes nothing.
func (r *Room) CommitRoll(ctx context.Context, fn func(context.Context) (DiceRoll, error)) (DiceRoll, error) {
	req := &commitRequest{ctx: ctx, fn: fn, result: make(chan commitResult, 1)}
	select {
	case r.requests <- request{commit: req}:
	case <-ctx.Done():
		return DiceRoll{}, ctx.Err()
	case <-r.done:
		return DiceRoll{}, ErrRoomClosed
	}
	select {
	case result := <-req.result:
		return result.roll, result.err
	case <-r.done:
		// The room can close after sending the committed result.
		select {
		case result := <-req.result:
			return result.roll, result.err
		default:
			return DiceRoll{}, ErrRoomClosed
		}
	}
}

func (r *Room) handleScene(req *sceneRequest, clients map[*Client]bool) {
	store, ok := r.store.(SceneStore)
	if !ok {
		req.result <- sceneResult{err: errors.New("scene storage is unavailable")}
		return
	}
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	switch req.action {
	case "create":
		scene, err := store.CreateScene(ctx, r.id, req.name, presetState(Empty()))
		if err != nil {
			req.result <- sceneResult{err: err}
			return
		}
		if err = r.switchScene(ctx, store, scene.ID, clients); err != nil {
			req.result <- sceneResult{err: err}
			return
		}
		scene.Active = true
		req.result <- sceneResult{value: scene}
	case "switch":
		req.result <- sceneResult{err: r.switchScene(ctx, store, req.id, clients)}
	default:
		req.result <- sceneResult{err: errors.New("unknown scene action")}
	}
}

// switchScene saves the live table into the active scene, loads the target, and sends new snapshots.
// It runs in the room loop, so no change lands between the save and the load.
func (r *Room) switchScene(ctx context.Context, store SceneStore, id string, clients map[*Client]bool) error {
	active, err := store.ActiveScene(ctx, r.id)
	if err != nil {
		return err
	}
	if active == id {
		return nil
	}
	target, err := store.LoadScene(ctx, r.id, id)
	if err != nil {
		return err
	}
	if active == "" {
		// No scene holds the live table yet. Keep it in a new scene so the switch loses nothing.
		for n := 1; ; n++ {
			if err := ctx.Err(); err != nil {
				return err
			}
			name := "Current table"
			if n > 1 {
				name += " " + strconv.Itoa(n)
			}
			scene, err := store.CreateScene(ctx, r.id, name, presetState(r.state))
			if err == nil {
				active = scene.ID
				break
			}
			if !errors.Is(err, ErrSceneExists) {
				return err
			}
		}
	}
	target.Rev = r.state.Rev + 1
	target.Visibility = nil
	target.Exploration = nil
	if err = store.SwitchScene(ctx, r.id, active, presetState(r.state), id, target); err != nil {
		return err
	}
	r.state = target
	for client := range r.measurements {
		r.clearMeasurement(client, clients)
	}
	for client := range clients {
		r.snapshot(client)
	}
	return nil
}

func presetState(state State) State {
	state.Rev = 0
	state.Visibility = nil
	state.Exploration = nil
	return state
}

func stringsHas(s, p string) bool { return len(s) >= len(p) && s[:len(p)] == p }
func (r *Room) roll(client *Client, msg Message, clients map[*Client]bool) {
	errorReply := func(message string) {
		r.send(client, map[string]any{"type": "error", "for": msg.Type, "error": message})
	}
	var payload struct {
		Expression string          `json:"expression"`
		Mode       string          `json:"mode"`
		Hidden     bool            `json:"hidden"`
		Faces      []int           `json:"faces"`
		Throws     json.RawMessage `json:"throws"`
	}
	if json.Unmarshal(msg.Payload, &payload) != nil || strings.TrimSpace(payload.Expression) == "" {
		errorReply("invalid dice expression")
		return
	}
	if payload.Hidden && client.Role != DM {
		errorReply("only the DM can roll privately")
		return
	}
	roll, err := ValidateRoll(payload.Expression, payload.Mode, payload.Faces, payload.Throws)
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
	roll.Hidden = payload.Hidden
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	saved, err := store.SaveDiceRoll(ctx, r.id, roll)
	cancel()
	if err != nil {
		errorReply("could not save dice roll")
		return
	}
	r.publishRoll(saved, clients)
}

// publishRoll caches a saved roll and sends it to clients. Players get only a notice for a hidden roll.
func (r *Room) publishRoll(saved DiceRoll, clients map[*Client]bool) {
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
		r.send(client, map[string]any{"type": "error", "for": msg.Type, "error": "dice.history needs before"})
		return
	}
	store, ok := r.store.(DiceHistoryStore)
	if !ok {
		r.send(client, map[string]any{"type": "error", "for": msg.Type, "error": "dice history is unavailable"})
		return
	}
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	rolls, err := store.LoadDiceHistory(ctx, r.id, payload.Before, client.Role == DM, historyPage+1)
	cancel()
	if err != nil {
		r.send(client, map[string]any{"type": "error", "for": msg.Type, "error": "could not load dice history"})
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

func (r *Room) chat(client *Client, msg Message, clients map[*Client]bool) {
	errorReply := func(message string) {
		r.send(client, map[string]any{"type": "error", "for": msg.Type, "error": message})
	}
	text, to, err := DecodeChatSend(msg, client.Account)
	if err != nil {
		errorReply(err.Error())
		return
	}
	if client.Account == "" || strings.TrimSpace(client.DisplayName) == "" {
		errorReply("chat sender identity is unavailable")
		return
	}
	store, ok := r.store.(ChatStore)
	if !ok {
		errorReply("chat storage is unavailable")
		return
	}
	message := ChatMessage{SenderAccountID: client.Account, SenderName: client.DisplayName, Text: text, To: to}
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	saved, err := store.SaveChatMessage(ctx, r.id, message)
	cancel()
	if err != nil {
		errorReply("could not save chat message")
		return
	}
	r.chatMessages = append(r.chatMessages, saved)
	if len(r.chatMessages) > historyPage {
		r.chatMessages = append([]ChatMessage{}, r.chatMessages[len(r.chatMessages)-historyPage:]...)
	}
	for c := range clients {
		if canRead(saved, c.Account) {
			r.send(c, map[string]any{"type": "chat.message", "message": saved})
		}
	}
}

func (r *Room) chatHistory(client *Client, msg Message) {
	var payload struct {
		Before string `json:"before"`
	}
	if json.Unmarshal(msg.Payload, &payload) != nil || payload.Before == "" {
		r.send(client, map[string]any{"type": "error", "for": msg.Type, "error": "chat.history needs before"})
		return
	}
	store, ok := r.store.(ChatStore)
	if !ok {
		r.send(client, map[string]any{"type": "error", "for": msg.Type, "error": "chat history is unavailable"})
		return
	}
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	messages, err := store.LoadChatHistory(ctx, r.id, client.Account, payload.Before, historyPage+1)
	cancel()
	if err != nil {
		r.send(client, map[string]any{"type": "error", "for": msg.Type, "error": "could not load chat history"})
		return
	}
	more := len(messages) > historyPage
	if more {
		messages = messages[:historyPage]
	}
	for i, j := 0, len(messages)-1; i < j; i, j = i+1, j-1 {
		messages[i], messages[j] = messages[j], messages[i]
	}
	if messages == nil {
		messages = []ChatMessage{}
	}
	r.send(client, map[string]any{"type": "chat.history", "messages": messages, "more": more})
}

func (r *Room) snapshot(c *Client) {
	state := r.state.ForAccount(c.Role, c.Account)
	messages, moreMessages := r.visibleChat(c.Account)
	snapshot := map[string]any{"type": "snapshot", "state": state, "rolls": visibleRolls(r.rolls, c.Role), "more_rolls": len(r.rolls) >= historyPage, "messages": messages, "more_messages": moreMessages}
	if c.Role == Player {
		snapshot["perms"] = r.perms.Effective(c.Account)
	}
	b, _ := json.Marshal(snapshot)
	r.sendBytes(c, b)
}

func (r *Room) visibleChat(account string) ([]ChatMessage, bool) {
	if store, ok := r.store.(ChatStore); ok {
		ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		messages, err := store.LoadRecentChatMessages(ctx, r.id, account, historyPage+1)
		cancel()
		if err == nil {
			more := len(messages) > historyPage
			if more {
				messages = messages[:historyPage]
			}
			for i, j := 0, len(messages)-1; i < j; i, j = i+1, j-1 {
				messages[i], messages[j] = messages[j], messages[i]
			}
			return messages, more
		}
	}
	visible := make([]ChatMessage, 0, historyPage)
	for _, message := range r.chatMessages {
		if canRead(message, account) {
			visible = append(visible, message)
		}
	}
	if len(visible) > historyPage {
		visible = visible[len(visible)-historyPage:]
	}
	return visible, len(visible) == historyPage
}

// changesView reports whether an event can change what a player sees through fog and walls.
func changesView(t string) bool {
	return stringsHas(t, "token") || stringsHas(t, "wall.") || stringsHas(t, "asset.") || stringsHas(t, "fog.") || t == "map.set" || t == "map.settings"
}

func (r *Room) clearMeasurement(client *Client, clients map[*Client]bool) {
	measurement, ok := r.measurements[client]
	if !ok {
		return
	}
	delete(r.measurements, client)
	for c := range clients {
		r.send(c, map[string]any{"type": "measure.clear", "id": measurement.ID})
	}
}
func (r *Room) clearPointer(client *Client, clients map[*Client]bool, except *Client) {
	pointer, ok := r.pointers[client]
	if !ok {
		return
	}
	delete(r.pointers, client)
	delete(r.pointerAt, client)
	for c := range clients {
		if c != except {
			r.send(c, map[string]any{"type": "pointer.clear", "id": pointer.ID})
		}
	}
}
func pointerRateLimited(last, now time.Time) bool {
	return !last.IsZero() && now.Sub(last) < 40*time.Millisecond
}
func capabilityFor(messageType string) string {
	switch {
	case messageType == CapTokenMove, messageType == "tokens.move":
		return CapTokenMove
	case messageType == "token.update", messageType == "tokens.update":
		return CapTokenEdit
	case messageType == "token.remove", messageType == "tokens.remove", messageType == "tokens.duplicate":
		return CapTokenCreate
	case messageType == CapDiceRoll:
		return CapDiceRoll
	case messageType == "measure.set":
		return CapMapMeasure
	case messageType == "pointer.set", messageType == "pointer.ping":
		return CapMapPointer
	case stringsHas(messageType, "combat."):
		return CapCombat
	case stringsHas(messageType, "drawing."):
		return CapDrawing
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
func (r *Room) dropClient(c *Client, clients map[*Client]bool) {
	r.clearMeasurement(c, clients)
	r.clearPointer(c, clients, nil)
	delete(clients, c)
	close(c.Send)
	c.once.Do(func() { close(c.Done) })
}

// Revoke closes every socket of an account. The client sees close code 4001 with the reason.
func (r *Room) Revoke(account, reason string) {
	select {
	case r.requests <- request{revoke: &revoke{account, reason}}:
	case <-r.done:
	}
}

// Online lists the account ids that have a live socket in the room.
func (r *Room) Online() []string {
	reply := make(chan []string, 1)
	select {
	case r.requests <- request{online: reply}:
	case <-r.done:
		return nil
	}
	select {
	case ids := <-reply:
		return ids
	case <-r.done: // the loop may exit with this request still queued
		return nil
	}
}
func (r *Room) Join(c *Client) bool {
	joined := make(chan bool, 1)
	select {
	case r.requests <- request{client: c, joined: joined}:
	case <-r.done:
		return false
	}
	select {
	case <-joined:
		return true
	case <-r.done:
		// A joined client can already have closed channels.
		select {
		case <-joined:
			return true
		default:
			return false
		}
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

func (r *Room) Notify(eventType string) {
	select {
	case r.requests <- request{notify: eventType}:
	case <-r.done:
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
	image, kind, walls, err := assets.ResolveAsset(ctx, r.id, c.Account, id)
	cancel()
	if err != nil || want != "" && kind != want || want == "" && kind != "effect" && kind != "prop" {
		return false, errors.New("asset not allowed here")
	}
	if m.Type == "map.set" {
		p["url"] = image
		// A map asset brings its walls. They come only from the asset, never from the client.
		if p["importWalls"] != false {
			for i, w := range walls {
				m.Walls = append(m.Walls, Wall{ID: "map-" + strconv.Itoa(i), X1: w[0], Y1: w[1], X2: w[2], Y2: w[3]})
			}
		}
	} else {
		p["image"] = image
	}
	if m.Type == "asset.add" {
		p["kind"] = kind
	}
	m.Payload, _ = json.Marshal(p)
	return true, nil
}
