package room

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"reflect"
	"strings"
	"sync"
	"testing"
	"testing/synctest"
	"time"
)

type memoryStore struct {
	mu    sync.Mutex
	state State
}

type sceneMemoryStore struct {
	mu             sync.Mutex
	state          State
	scenes         map[string]State
	names          map[string]string
	active         string
	sequence       int
	failSave       bool
	createErr      error
	createAttempts int
}

func cloneState(t State) State {
	b, _ := json.Marshal(t)
	var out State
	_ = json.Unmarshal(b, &out)
	return out
}
func (m *sceneMemoryStore) SaveRoom(_ context.Context, _ string, state State) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	if m.failSave {
		return errors.New("save failed")
	}
	m.state = cloneState(state)
	return nil
}
func (m *sceneMemoryStore) ActiveScene(context.Context, string) (string, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	return m.active, nil
}
func (m *sceneMemoryStore) CreateScene(_ context.Context, _ string, name string, state State) (Scene, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.createAttempts++
	if m.createErr != nil {
		return Scene{}, m.createErr
	}
	for _, existing := range m.names {
		if existing == name {
			return Scene{}, ErrSceneExists
		}
	}
	m.sequence++
	id := fmt.Sprint(m.sequence)
	if m.scenes == nil {
		m.scenes = map[string]State{}
	}
	if m.names == nil {
		m.names = map[string]string{}
	}
	m.scenes[id] = cloneState(state)
	m.names[id] = name
	return Scene{ID: id, Name: name}, nil
}
func (m *sceneMemoryStore) SwitchScene(_ context.Context, _ string, from string, saved State, to string, live State) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	if m.failSave {
		return errors.New("save failed")
	}
	if _, ok := m.scenes[from]; !ok {
		return errors.New("missing scene")
	}
	if _, ok := m.scenes[to]; !ok {
		return errors.New("missing scene")
	}
	m.scenes[from] = cloneState(saved)
	m.active = to
	m.state = cloneState(live)
	return nil
}
func (m *sceneMemoryStore) LoadScene(_ context.Context, _ string, id string) (State, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	state, ok := m.scenes[id]
	if !ok {
		return State{}, errors.New("missing scene")
	}
	return cloneState(state), nil
}

type diceMemoryStore struct {
	mu    sync.Mutex
	rolls []DiceRoll
	fail  bool
}

type chatMemoryStore struct {
	mu       sync.Mutex
	messages []ChatMessage
	fail     bool
}

func (m *chatMemoryStore) SaveRoom(context.Context, string, State) error { return nil }
func (m *chatMemoryStore) SaveChatMessage(_ context.Context, _ string, message ChatMessage) (ChatMessage, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	if m.fail {
		return ChatMessage{}, errors.New("db down")
	}
	message.ID = fmt.Sprintf("message-%d", len(m.messages)+1)
	message.CreatedAt = time.Now().UTC()
	m.messages = append(m.messages, message)
	return message, nil
}
func (m *chatMemoryStore) LoadRecentChatMessages(_ context.Context, _ string, account string, limit int) ([]ChatMessage, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	out := []ChatMessage{}
	for i := len(m.messages) - 1; i >= 0 && len(out) < limit; i-- {
		if canRead(m.messages[i], account) {
			out = append(out, m.messages[i])
		}
	}
	return out, nil
}
func (m *chatMemoryStore) LoadChatHistory(_ context.Context, _ string, account, before string, limit int) ([]ChatMessage, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	out := []ChatMessage{}
	found := false
	for i := len(m.messages) - 1; i >= 0 && len(out) < limit; i-- {
		if found && canRead(m.messages[i], account) {
			out = append(out, m.messages[i])
		}
		if m.messages[i].ID == before {
			found = true
		}
	}
	return out, nil
}

func (m *diceMemoryStore) LoadDiceHistory(_ context.Context, _, before string, includeHidden bool, limit int) ([]DiceRoll, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	var out []DiceRoll
	found := false
	for i := len(m.rolls) - 1; i >= 0 && len(out) < limit; i-- {
		if found && (includeHidden || !m.rolls[i].Hidden) {
			out = append(out, m.rolls[i])
		}
		if m.rolls[i].ID == before {
			found = true
		}
	}
	return out, nil
}
func (m *diceMemoryStore) SaveRoom(context.Context, string, State) error { return nil }
func (m *diceMemoryStore) SaveDiceRoll(_ context.Context, _ string, roll DiceRoll) (DiceRoll, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	if m.fail {
		return DiceRoll{}, fmt.Errorf("database unavailable")
	}
	roll.ID = fmt.Sprintf("roll-%d", len(m.rolls)+1)
	roll.CreatedAt = time.Now().UTC()
	m.rolls = append(m.rolls, roll)
	return roll, nil
}

func (m *memoryStore) ResolveAsset(_ context.Context, _, _, id string) (string, string, [][4]float64, error) {
	kinds := map[string]string{"prop": "prop", "map": "map", "token": "token", "walled": "map"}
	if kinds[id] == "" {
		return "", "", nil, errors.New("missing")
	}
	if id == "walled" {
		return "/img/" + id, "map", [][4]float64{{100, 0, 100, 200}, {0, 100, 50, 100}}, nil
	}
	return "/img/" + id, kinds[id], nil, nil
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
		account := fmt.Sprintf("player-%d", i)
		if role == DM {
			account = "dm"
		}
		list[i] = &Client{Role: role, Account: account, Send: make(chan []byte, 128), Done: make(chan struct{})}
		if !r.Join(list[i]) {
			t.Fatal("join failed")
		}
		<-list[i].Send
	}
	return r, list
}

func TestSceneSwitchSavesLiveSceneLoadsTargetAndFiltersSnapshots(t *testing.T) {
	old := Empty()
	old.Rev = 4
	old.Tokens["old"] = Token{ID: "old", Name: "Old"}
	want := Empty()
	want.Rev = 70
	want.Map = &Map{URL: "/map.jpg", Width: 100, Height: 100, Grid: 10, FeetPerGrid: 5}
	want.Tokens["visible"] = Token{ID: "visible", Name: "Visible"}
	want.Tokens["hidden"] = Token{ID: "hidden", Name: "Hidden", Hidden: true}
	want.Fog = []Fog{{ID: "fog", Mode: "hide", Shape: "rect"}}
	want.Drawings = []Drawing{{ID: "drawing", Kind: "text", Text: "Keep"}}
	want.Walls = []Wall{{ID: "wall", X1: 1, Y1: 2, X2: 3, Y2: 4}}
	want.Combat = Combat{Entries: []Entry{{ID: "secret", Name: "Secret", Hidden: true}, {ID: "public", Name: "Public"}}}
	want.Assets["asset"] = AssetPlacement{ID: "asset", AssetID: "library", Kind: "prop", Image: "/asset.png"}
	want.Explored = map[string]map[string]bool{"player": {"1:2": true}, "other": {"3:4": true}}
	store := &sceneMemoryStore{scenes: map[string]State{"saved": want, "live": Empty()}, active: "live"}
	perms := Perms{Defaults: map[string]bool{CapCombat: false}, Overrides: map[string]map[string]bool{}}
	r := NewWithRolls("campaign", old, []DiceRoll{{ID: "existing-roll"}}, perms, store)
	ctx, cancel := context.WithCancel(context.Background())
	go r.Run(ctx)
	dm := &Client{Role: DM, Account: "dm", Send: make(chan []byte, 8), Done: make(chan struct{})}
	player := &Client{Role: Player, Account: "player", Send: make(chan []byte, 8), Done: make(chan struct{})}
	r.Join(dm)
	r.Join(player)
	<-dm.Send
	<-player.Send
	if _, err := r.Scene(context.Background(), "switch", "saved", ""); err != nil {
		t.Fatal(err)
	}
	var dmSnapshot, playerSnapshot struct {
		Type  string          `json:"type"`
		State State           `json:"state"`
		Rolls []DiceRoll      `json:"rolls"`
		Perms map[string]bool `json:"perms"`
	}
	if err := json.Unmarshal(<-dm.Send, &dmSnapshot); err != nil {
		t.Fatal(err)
	}
	if err := json.Unmarshal(<-player.Send, &playerSnapshot); err != nil {
		t.Fatal(err)
	}
	if dmSnapshot.State.Rev != 5 {
		t.Fatalf("load revision=%d want 5", dmSnapshot.State.Rev)
	}
	if dmSnapshot.State.Map.URL != "/map.jpg" || len(dmSnapshot.State.Fog) != 1 || len(dmSnapshot.State.Drawings) != 1 || len(dmSnapshot.State.Walls) != 1 || len(dmSnapshot.State.Assets) != 1 || len(dmSnapshot.State.Explored) != 2 {
		t.Fatalf("persistent state was not restored: %+v", dmSnapshot.State)
	}
	if _, ok := dmSnapshot.State.Tokens["hidden"]; !ok {
		t.Fatal("DM snapshot lost hidden token")
	}
	if _, ok := playerSnapshot.State.Tokens["hidden"]; ok {
		t.Fatal("player snapshot exposed hidden token")
	}
	if len(playerSnapshot.State.Combat.Entries) != 1 || playerSnapshot.State.Combat.Entries[0].ID != "public" {
		t.Fatalf("player combat leaked hidden entry: %+v", playerSnapshot.State.Combat)
	}
	if playerSnapshot.State.Explored != nil || len(playerSnapshot.State.Exploration) != 1 || playerSnapshot.State.Exploration[0].X != 1 {
		t.Fatalf("player exploration was not account-filtered: %+v", playerSnapshot.State)
	}
	if len(dmSnapshot.Rolls) != 1 || len(playerSnapshot.Rolls) != 1 || playerSnapshot.Perms[CapCombat] {
		t.Fatalf("load changed dice history or permissions: DM rolls=%v player rolls=%v perms=%v", dmSnapshot.Rolls, playerSnapshot.Rolls, playerSnapshot.Perms)
	}
	store.mu.Lock()
	saved := store.state
	active, live := store.active, store.scenes["live"]
	store.mu.Unlock()
	if saved.Rev != 5 || saved.Tokens["old"].ID != "" || saved.Assets["asset"].Image != "/asset.png" {
		t.Fatalf("loaded live state not saved: %+v", saved)
	}
	if active != "saved" || live.Tokens["old"].ID != "old" {
		t.Fatalf("old scene not saved or active not set: active=%q live=%+v", active, live)
	}
	cancel()
	<-r.done
}

func TestSceneSwitchPreservesUnassignedLiveTable(t *testing.T) {
	for _, tc := range []struct {
		name     string
		occupied []string
		want     string
	}{
		{name: "unused", want: "Current table"},
		{name: "legacy collisions", occupied: []string{"Current table", "Current table (live)", "Current table (saved)"}, want: "Current table 2"},
		{name: "numbered gap", occupied: []string{"Current table", "Current table (live)", "Current table (saved)", "Current table 2", "Current table 4"}, want: "Current table 3"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			live := Empty()
			live.Rev = 4
			live.Map = &Map{URL: "/live.png", Width: 100, Height: 100, Grid: 10, FeetPerGrid: 5}
			live.Tokens["hero"] = Token{ID: "hero", Name: "Keep"}
			live.Fog = []Fog{{ID: "fog", Mode: "hide", Shape: "rect"}}
			live.Explored = map[string]map[string]bool{"player": {"1:2": true}}
			target := Empty()
			target.Rev = 70
			target.Map = &Map{URL: "/target.png", Width: 200, Height: 200, Grid: 10, FeetPerGrid: 5}
			store := &sceneMemoryStore{state: cloneState(live), scenes: map[string]State{"target": cloneState(target)}, names: map[string]string{"target": "Target"}}
			before := map[string]State{"target": cloneState(target)}
			beforeNames := map[string]string{"target": "Target"}
			for i, name := range tc.occupied {
				id := fmt.Sprintf("occupied-%d", i)
				state := Empty()
				state.Tokens[id] = Token{ID: id, Name: name}
				store.scenes[id] = cloneState(state)
				store.names[id] = name
				before[id] = cloneState(state)
				beforeNames[id] = name
			}
			r := New("campaign", live, store)
			ctx, cancel := context.WithCancel(context.Background())
			go r.Run(ctx)
			t.Cleanup(func() { cancel(); <-r.done })
			dm := &Client{Role: DM, Account: "dm", Send: make(chan []byte, 8), Done: make(chan struct{})}
			r.Join(dm)
			<-dm.Send
			if _, err := r.Scene(context.Background(), "switch", "target", ""); err != nil {
				t.Fatal(err)
			}
			var snapshot struct {
				Type  string `json:"type"`
				State State  `json:"state"`
			}
			if err := json.Unmarshal(<-dm.Send, &snapshot); err != nil {
				t.Fatal(err)
			}
			target.Rev = live.Rev + 1
			if snapshot.Type != "snapshot" || !reflect.DeepEqual(cloneState(snapshot.State), cloneState(target)) {
				t.Fatalf("target snapshot=%+v want %+v", snapshot, target)
			}
			store.mu.Lock()
			active, savedLive := store.active, cloneState(store.state)
			preservedID, preservedName := "", ""
			for id, previous := range before {
				if !reflect.DeepEqual(store.scenes[id], previous) || store.names[id] != beforeNames[id] {
					t.Errorf("existing scene %q changed: %+v", id, store.scenes[id])
				}
			}
			for id, state := range store.scenes {
				if _, ok := before[id]; !ok {
					preservedID, preservedName = id, store.names[id]
					if !reflect.DeepEqual(state, cloneState(presetState(live))) {
						t.Errorf("preserved scene lost live state: %+v", state)
					}
				}
			}
			count := len(store.scenes)
			store.mu.Unlock()
			if count != len(before)+1 || preservedID == "" || preservedName != tc.want {
				t.Fatalf("preserved ID=%q name=%q count=%d want name=%q count=%d", preservedID, preservedName, count, tc.want, len(before)+1)
			}
			if active != "target" || !reflect.DeepEqual(savedLive, cloneState(target)) {
				t.Fatalf("active=%q live=%+v want target", active, savedLive)
			}
			if _, err := r.Scene(context.Background(), "switch", preservedID, ""); err != nil {
				t.Fatal(err)
			}
			if err := json.Unmarshal(<-dm.Send, &snapshot); err != nil {
				t.Fatal(err)
			}
			live.Rev += 2
			if !reflect.DeepEqual(cloneState(snapshot.State), cloneState(live)) {
				t.Fatalf("return snapshot lost live state: %+v want %+v", snapshot.State, live)
			}
		})
	}
}

func TestSceneSwitchPreserveCreateError(t *testing.T) {
	for _, injected := range []error{errors.New("storage unavailable"), context.DeadlineExceeded} {
		t.Run(injected.Error(), func(t *testing.T) {
			live := Empty()
			live.Rev = 3
			live.Tokens["live"] = Token{ID: "live", Name: "Keep"}
			target := Empty()
			store := &sceneMemoryStore{state: cloneState(live), scenes: map[string]State{"target": cloneState(target)}, createErr: injected}
			r := New("campaign", live, store)
			ctx, cancel := context.WithCancel(context.Background())
			go r.Run(ctx)
			t.Cleanup(func() { cancel(); <-r.done })
			dm := &Client{Role: DM, Account: "dm", Send: make(chan []byte, 8), Done: make(chan struct{})}
			r.Join(dm)
			<-dm.Send
			if _, err := r.Scene(context.Background(), "switch", "target", ""); !errors.Is(err, injected) {
				t.Fatalf("switch error=%v want %v", err, injected)
			}
			store.mu.Lock()
			if store.createAttempts != 1 || store.sequence != 0 || len(store.scenes) != 1 || len(store.names) != 0 || store.active != "" || !reflect.DeepEqual(store.state, cloneState(live)) || !reflect.DeepEqual(store.scenes["target"], cloneState(target)) {
				t.Errorf("failed preservation changed storage or retried: %+v", store)
			}
			store.mu.Unlock()
			select {
			case message := <-dm.Send:
				t.Fatalf("failed preservation sent client update: %s", message)
			default:
			}
			r.Join(dm)
			var snapshot struct {
				State State `json:"state"`
			}
			if err := json.Unmarshal(<-dm.Send, &snapshot); err != nil {
				t.Fatal(err)
			}
			if !reflect.DeepEqual(cloneState(snapshot.State), cloneState(live)) {
				t.Fatalf("failed preservation changed room state: %+v", snapshot.State)
			}
		})
	}
}

func TestFailedSceneSwitchKeepsLiveStateAndSendsNoSnapshot(t *testing.T) {
	state := Empty()
	state.Rev = 3
	state.Tokens["live"] = Token{ID: "live"}
	store := &sceneMemoryStore{scenes: map[string]State{"saved": Empty(), "live": Empty()}, active: "live", failSave: true}
	r := New("campaign", state, store)
	ctx, cancel := context.WithCancel(context.Background())
	go r.Run(ctx)
	dm := &Client{Role: DM, Account: "dm", Send: make(chan []byte, 8), Done: make(chan struct{})}
	r.Join(dm)
	<-dm.Send
	if _, err := r.Scene(context.Background(), "switch", "saved", ""); err == nil {
		t.Fatal("switch succeeded when live save failed")
	}
	store.mu.Lock()
	active := store.active
	store.mu.Unlock()
	if active != "live" {
		t.Fatalf("failed switch changed active scene to %q", active)
	}
	select {
	case message := <-dm.Send:
		t.Fatalf("failed switch sent client update: %s", message)
	default:
	}
	cancel()
	<-r.done
}

func TestSceneSwitchRoundTripKeepsTokensFogAndExploration(t *testing.T) {
	state := Empty()
	state.Map = &Map{URL: "/a.png", Width: 100, Height: 100, Grid: 10, FeetPerGrid: 5}
	state.Tokens["t"] = Token{ID: "t", Name: "Keep"}
	state.Fog = []Fog{{ID: "f", Mode: "hide", Shape: "rect"}}
	state.Explored = map[string]map[string]bool{"player": {"1:2": true}}
	store := &sceneMemoryStore{scenes: map[string]State{"a": Empty(), "b": Empty()}, active: "a"}
	r := New("campaign", state, store)
	ctx, cancel := context.WithCancel(context.Background())
	go r.Run(ctx)
	dm := &Client{Role: DM, Account: "dm", Send: make(chan []byte, 8), Done: make(chan struct{})}
	r.Join(dm)
	<-dm.Send
	for _, id := range []string{"b", "a"} {
		if _, err := r.Scene(context.Background(), "switch", id, ""); err != nil {
			t.Fatal(err)
		}
		<-dm.Send
	}
	var snap struct {
		State State `json:"state"`
	}
	r.Join(dm)
	if err := json.Unmarshal(<-dm.Send, &snap); err != nil {
		t.Fatal(err)
	}
	got := snap.State
	if got.Map == nil || got.Map.URL != "/a.png" || got.Tokens["t"].Name != "Keep" || len(got.Fog) != 1 || !got.Explored["player"]["1:2"] {
		t.Fatalf("round trip lost scene state: %+v", got)
	}
	cancel()
	<-r.done
}

func TestSceneCreateSavesLiveTableAndSwitchesToBlankScene(t *testing.T) {
	state := Empty()
	state.Rev = 8
	state.Map = &Map{URL: "/a.png", Width: 100, Height: 100, Grid: 10, FeetPerGrid: 5}
	store := &sceneMemoryStore{}
	r := New("campaign", state, store)
	ctx, cancel := context.WithCancel(context.Background())
	go r.Run(ctx)
	dm := &Client{Role: DM, Account: "dm", Send: make(chan []byte, 8), Done: make(chan struct{})}
	r.Join(dm)
	<-dm.Send
	value, err := r.Scene(context.Background(), "create", "", "Cave")
	if err != nil {
		t.Fatal(err)
	}
	scene := value.(Scene)
	var snap struct {
		State State `json:"state"`
	}
	if err := json.Unmarshal(<-dm.Send, &snap); err != nil {
		t.Fatal(err)
	}
	if snap.State.Map != nil || snap.State.Rev != 9 {
		t.Fatalf("blank scene not loaded: %+v", snap.State)
	}
	store.mu.Lock()
	active, scenes := store.active, store.scenes
	store.mu.Unlock()
	if active != scene.ID || len(scenes) != 2 {
		t.Fatalf("active=%q scenes=%d", active, len(scenes))
	}
	kept := false
	for id, saved := range scenes {
		if id != scene.ID && saved.Map != nil && saved.Map.URL == "/a.png" {
			kept = true
		}
	}
	if !kept {
		t.Fatal("live table was not saved before the switch")
	}
	cancel()
	<-r.done
}

func TestCombatBroadcastUsesSameRevisionAndFilteredView(t *testing.T) {
	r, clients := startTestRoom(t, 2)
	dm, player := clients[0], clients[1]
	for _, msg := range []Message{
		{Type: "combat.add", Payload: json.RawMessage(`{"id":"hidden","name":"Secret","init":20,"hidden":true}`)},
		{Type: "combat.add", Payload: json.RawMessage(`{"id":"hero","name":"Hero","init":10}`)},
		{Type: "combat.turn", Payload: json.RawMessage(`{"action":"start"}`)},
	} {
		if !r.Submit(dm, msg) {
			t.Fatal("submit failed")
		}
		var dmEvent, playerEvent struct {
			Type   string `json:"type"`
			Rev    int64  `json:"rev"`
			Change struct {
				Type    string `json:"type"`
				Payload Combat `json:"payload"`
			} `json:"change"`
		}
		for i, client := range []*Client{dm, player} {
			select {
			case b := <-client.Send:
				if i == 0 {
					_ = json.Unmarshal(b, &dmEvent)
				} else {
					_ = json.Unmarshal(b, &playerEvent)
				}
			case <-time.After(time.Second):
				t.Fatal("combat event timeout")
			}
		}
		if dmEvent.Change.Type != "combat.set" || playerEvent.Change.Type != "combat.set" || dmEvent.Rev != playerEvent.Rev {
			t.Fatalf("events differ: %+v %+v", dmEvent, playerEvent)
		}
		for _, entry := range playerEvent.Change.Payload.Entries {
			if entry.ID == "hidden" {
				t.Fatalf("hidden entry leaked: %+v", playerEvent.Change.Payload)
			}
		}
		if msg.Type == "combat.turn" && (!playerEvent.Change.Payload.Masked || playerEvent.Change.Payload.Active != "") {
			t.Fatalf("hidden turn not masked: %+v", playerEvent.Change.Payload)
		}
	}
	for _, c := range clients {
		r.Leave(c)
	}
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
		if e.Change.Type != "view.set" || len(e.Change.Payload["tokens"].(map[string]any)) != 0 {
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
				Type    string         `json:"type"`
				Payload map[string]any `json:"payload"`
			} `json:"change"`
		}
		_ = json.Unmarshal(b, &e)
		if e.Change.Type != "view.set" || e.Change.Payload["tokens"].(map[string]any)["t"] == nil {
			t.Fatalf("unexpected reveal event: %s", b)
		}
	case <-time.After(time.Second):
		t.Fatal("player got no reveal event")
	}
	for _, c := range clients {
		r.Leave(c)
	}
}

func TestPlayerViewSendsTokenEntryExitWithoutLeakingOtherOwners(t *testing.T) {
	state := Empty()
	state.Map = &Map{URL: "map", Width: 120, Height: 60, Grid: 10}
	state.Tokens["scout"] = Token{ID: "scout", Name: "Scout", X: 10, Y: 10, OwnerAccountID: "owner", VisionRadius: 2}
	r := New("campaign", state, &memoryStore{})
	go r.Run(context.Background())
	dm := &Client{Role: DM, Account: "dm", Send: make(chan []byte, 16), Done: make(chan struct{})}
	owner := &Client{Role: Player, Account: "owner", Send: make(chan []byte, 16), Done: make(chan struct{})}
	other := &Client{Role: Player, Account: "other", Send: make(chan []byte, 16), Done: make(chan struct{})}
	for _, c := range []*Client{dm, owner, other} {
		r.Join(c)
		<-c.Send
	}
	if !r.Submit(dm, Message{Type: "token.add", Payload: json.RawMessage(`{"id":"target","name":"Target","x":70,"y":10}`)}) {
		t.Fatal("submit failed")
	}
	for _, c := range []*Client{dm, owner, other} {
		<-c.Send
	}
	if !r.Submit(dm, Message{Type: "token.move", Payload: json.RawMessage(`{"id":"scout","x":60,"y":10}`)}) {
		t.Fatal("submit failed")
	}
	var ownerEvent struct {
		Rev    int64 `json:"rev"`
		Change struct {
			Type    string `json:"type"`
			Payload struct {
				Tokens map[string]Token `json:"tokens"`
			} `json:"payload"`
		} `json:"change"`
	}
	if err := json.Unmarshal(<-owner.Send, &ownerEvent); err != nil {
		t.Fatal(err)
	}
	if ownerEvent.Change.Type != "view.set" || ownerEvent.Change.Payload.Tokens["target"].ID != "target" {
		t.Fatalf("target did not enter owner view: %+v", ownerEvent)
	}
	var otherEvent map[string]any
	if err := json.Unmarshal(<-other.Send, &otherEvent); err != nil {
		t.Fatal(err)
	}
	if strings.Contains(fmt.Sprint(otherEvent), "target") || strings.Contains(fmt.Sprint(otherEvent), "scout") {
		t.Fatalf("other account saw private tokens: %v", otherEvent)
	}
	if !r.Submit(dm, Message{Type: "token.move", Payload: json.RawMessage(`{"id":"scout","x":10,"y":10}`)}) {
		t.Fatal("submit failed")
	}
	var exit struct {
		Change struct {
			Payload struct {
				Tokens map[string]Token `json:"tokens"`
			} `json:"payload"`
		} `json:"change"`
	}
	if err := json.Unmarshal(<-owner.Send, &exit); err != nil {
		t.Fatal(err)
	}
	if _, ok := exit.Change.Payload.Tokens["target"]; ok {
		t.Fatal("target stayed visible after leaving vision")
	}
	for _, c := range []*Client{dm, owner, other} {
		r.Leave(c)
	}
}

func TestFogRemoveBroadcastsToPlayers(t *testing.T) {
	r, clients := startTestRoom(t, 2)
	dm, player := clients[0], clients[1]
	for _, msg := range []Message{
		{Type: "fog.add", Payload: json.RawMessage(`{"id":"f","mode":"hide","shape":"rect","points":[[0,0],[10,10]]}`)},
		{Type: "fog.remove", Payload: json.RawMessage(`{"id":"f"}`)},
	} {
		if !r.Submit(dm, msg) {
			t.Fatal("submit failed")
		}
		for _, c := range clients {
			<-c.Send
		}
	}
	_ = r.Submit(dm, Message{Type: "fog.add", Payload: json.RawMessage(`{"id":"g","mode":"hide","shape":"rect","points":[[0,0],[10,10]]}`)})
	for _, c := range clients {
		<-c.Send
	}
	_ = r.Submit(dm, Message{Type: "fog.remove", Payload: json.RawMessage(`{"id":"g"}`)})
	select {
	case b := <-player.Send:
		if !strings.Contains(string(b), `"fog":[]`) || !strings.Contains(string(b), `"view.set"`) {
			t.Fatalf("unexpected event: %s", b)
		}
	case <-time.After(time.Second):
		t.Fatal("player did not receive fog.remove")
	}
	for _, c := range clients {
		r.Leave(c)
	}
}

func TestDiceRollBroadcastsAfterSaveAndLoadsIntoSnapshot(t *testing.T) {
	store := &diceMemoryStore{}
	r := New("campaign-a", Empty(), store)
	go r.Run(context.Background())
	roller := &Client{Role: Player, Account: "account-a", DisplayName: "Aria", Send: make(chan []byte, 8), Done: make(chan struct{})}
	other := &Client{Role: DM, Account: "account-b", DisplayName: "Bram", Send: make(chan []byte, 8), Done: make(chan struct{})}
	for _, c := range []*Client{roller, other} {
		if !r.Join(c) {
			t.Fatal("join failed")
		}
		<-c.Send
	}
	separate := New("campaign-b", Empty(), store)
	go separate.Run(context.Background())
	separateClient := &Client{Role: Player, Account: "account-c", DisplayName: "Cora", Send: make(chan []byte, 8), Done: make(chan struct{})}
	if !separate.Join(separateClient) {
		t.Fatal("separate campaign join failed")
	}
	<-separateClient.Send
	if !r.Submit(roller, Message{Type: "dice.roll", Payload: json.RawMessage(`{"expression":"2d6+3","faces":[2,5],"throws":{"steps":3}}`)}) {
		t.Fatal("submit failed")
	}
	for _, c := range []*Client{roller, other} {
		select {
		case data := <-c.Send:
			var message struct {
				Type string   `json:"type"`
				Roll DiceRoll `json:"roll"`
			}
			if err := json.Unmarshal(data, &message); err != nil {
				t.Fatal(err)
			}
			if message.Type != "dice.roll" || message.Roll.RollerName != "Aria" || len(message.Roll.Dice) != 2 || message.Roll.Total != message.Roll.Dice[0]+message.Roll.Dice[1]+3 {
				t.Fatalf("unexpected roll: %s", data)
			}
		case <-time.After(time.Second):
			t.Fatal("roll was not broadcast")
		}
	}
	if len(store.rolls) != 1 || store.rolls[0].RollerAccountID != "account-a" {
		t.Fatalf("saved rolls: %+v", store.rolls)
	}
	select {
	case data := <-separateClient.Send:
		t.Fatalf("roll crossed campaign boundary: %s", data)
	case <-time.After(40 * time.Millisecond):
	}

	loaded := NewWithRolls("campaign-a", Empty(), store.rolls, Perms{}, store)
	go loaded.Run(context.Background())
	reloaded := &Client{Role: Player, Send: make(chan []byte, 4), Done: make(chan struct{})}
	if !loaded.Join(reloaded) {
		t.Fatal("reload join failed")
	}
	var snapshot struct {
		Rolls []DiceRoll `json:"rolls"`
	}
	if err := json.Unmarshal(<-reloaded.Send, &snapshot); err != nil {
		t.Fatal(err)
	}
	if len(snapshot.Rolls) != 1 || snapshot.Rolls[0].ID != store.rolls[0].ID {
		t.Fatalf("history not reloaded: %+v", snapshot.Rolls)
	}
	separate.Leave(separateClient)
	r.Leave(roller)
	r.Leave(other)
	loaded.Leave(reloaded)
}

func TestDiceRollRejectsInvalidInputAndDoesNotBroadcastFailedSave(t *testing.T) {
	store := &diceMemoryStore{fail: true}
	r := New("campaign-a", Empty(), store)
	go r.Run(context.Background())
	roller := &Client{Role: Player, Account: "account-a", DisplayName: "Aria", Send: make(chan []byte, 4), Done: make(chan struct{})}
	listener := &Client{Role: Player, Account: "account-b", DisplayName: "Bram", Send: make(chan []byte, 4), Done: make(chan struct{})}
	r.Join(roller)
	r.Join(listener)
	<-roller.Send
	<-listener.Send
	r.Submit(roller, Message{Type: "dice.roll", Payload: json.RawMessage(`{"expression":"101d100"}`)})
	var response map[string]any
	if err := json.Unmarshal(<-roller.Send, &response); err != nil || response["type"] != "error" {
		t.Fatalf("invalid input response: %v %v", response, err)
	}
	if len(store.rolls) != 0 {
		t.Fatal("invalid input reached storage")
	}
	r.Submit(roller, Message{Type: "dice.roll", Payload: json.RawMessage(`{"expression":"d20","faces":[9]}`)})
	if err := json.Unmarshal(<-roller.Send, &response); err != nil || response["type"] != "error" {
		t.Fatalf("save failure response: %v %v", response, err)
	}
	select {
	case b := <-listener.Send:
		t.Fatalf("unsaved roll was broadcast: %s", b)
	case <-time.After(40 * time.Millisecond):
	}
	r.Leave(roller)
	r.Leave(listener)
}

func TestPlayerCapabilityDenialsAndLivePermissionPush(t *testing.T) {
	state := Empty()
	state.Tokens["hero"] = Token{ID: "hero", Name: "Hero"}
	r := NewWithRolls("campaign", state, nil, Perms{Defaults: map[string]bool{CapTokenMove: false, CapDiceRoll: false}, Overrides: map[string]map[string]bool{"player": {CapCombat: true, "other-player": false}}}, &memoryStore{})
	go r.Run(context.Background())
	player := &Client{Role: Player, Account: "player", Send: make(chan []byte, 8), Done: make(chan struct{})}
	if !r.Join(player) {
		t.Fatal("join failed")
	}
	var snapshot map[string]any
	if err := json.Unmarshal(<-player.Send, &snapshot); err != nil {
		t.Fatal(err)
	}
	perms := snapshot["perms"].(map[string]any)
	snapshotBytes, _ := json.Marshal(snapshot)
	if perms[CapCombat] != true || perms[CapTokenMove] != false || perms[CapDiceRoll] != false || strings.Contains(string(snapshotBytes), "other-player") {
		t.Fatalf("unexpected player permissions: %v", snapshot["perms"])
	}
	for _, msg := range []Message{
		{Type: "token.move", Payload: json.RawMessage(`{"id":"hero","x":2,"y":3}`)},
		{Type: "dice.roll", Payload: json.RawMessage(`{"expression":"d20"}`)},
	} {
		if !r.Submit(player, msg) {
			t.Fatal("submit failed")
		}
		var response map[string]string
		if err := json.Unmarshal(<-player.Send, &response); err != nil || response["error"] != "permission denied: "+msg.Type {
			t.Fatalf("denial response=%v err=%v", response, err)
		}
	}
	if !r.Submit(player, Message{Type: "combat.add", Payload: json.RawMessage(`{"id":"mine","name":"Mine","init":10}`)}) {
		t.Fatal("submit failed")
	}
	var event map[string]any
	if err := json.Unmarshal(<-player.Send, &event); err != nil || event["type"] != "event" {
		t.Fatalf("allowed combat action failed: %v %v", event, err)
	}
	next := Perms{Defaults: map[string]bool{CapTokenMove: false, CapDiceRoll: false, CapCombat: false}}
	if !r.SetPerms(next) {
		t.Fatal("permission update failed")
	}
	var update map[string]any
	if err := json.Unmarshal(<-player.Send, &update); err != nil || update["type"] != "perms" {
		t.Fatalf("permission update message=%v err=%v", update, err)
	}
	if !r.Submit(player, Message{Type: "combat.add", Payload: json.RawMessage(`{"id":"second","name":"Second","init":9}`)}) {
		t.Fatal("submit failed")
	}
	var denied map[string]string
	if err := json.Unmarshal(<-player.Send, &denied); err != nil || denied["error"] != "permission denied: combat" || denied["for"] != "combat.add" {
		t.Fatalf("updated permission was not enforced: %v %v", denied, err)
	}
	r.Leave(player)
}

func TestChatPrivateFanoutHistoryAndDMBypass(t *testing.T) {
	store := &chatMemoryStore{}
	r := NewWithRolls("campaign", Empty(), nil, Perms{Defaults: map[string]bool{CapChat: true, CapChatPrivate: true}}, store)
	go r.Run(context.Background())
	clients := []*Client{
		{Role: Player, Account: "a", DisplayName: "A", Send: make(chan []byte, 8), Done: make(chan struct{})},
		{Role: Player, Account: "b", DisplayName: "B", Send: make(chan []byte, 8), Done: make(chan struct{})},
		{Role: Player, Account: "c", DisplayName: "C", Send: make(chan []byte, 8), Done: make(chan struct{})},
		{Role: DM, Account: "d", DisplayName: "DM", Send: make(chan []byte, 8), Done: make(chan struct{})},
	}
	for _, client := range clients {
		if !r.Join(client) {
			t.Fatal("join failed")
		}
		recv(t, client)
	}
	if !r.Submit(clients[0], Message{Type: "chat.send", Payload: json.RawMessage(`{"text":"secret","to":["b"]}`)}) {
		t.Fatal("private send failed")
	}
	for _, i := range []int{0, 1} {
		got := recv(t, clients[i])
		var typ string
		json.Unmarshal(got["type"], &typ)
		if typ != "chat.message" {
			t.Fatalf("participant received %s", typ)
		}
	}
	for _, i := range []int{2, 3} {
		select {
		case b := <-clients[i].Send:
			t.Fatalf("private message leaked to %s: %s", clients[i].Account, b)
		default:
		}
	}
	if !r.Submit(clients[3], Message{Type: "chat.send", Payload: json.RawMessage(`{"text":"group"}`)}) {
		t.Fatal("DM group send failed")
	}
	for _, client := range clients {
		got := recv(t, client)
		var typ string
		json.Unmarshal(got["type"], &typ)
		if typ != "chat.message" {
			t.Fatalf("group message type %s", typ)
		}
	}
	for _, i := range []int{2, 3} {
		r.snapshot(clients[i])
		snap := recv(t, clients[i])
		var messages []ChatMessage
		json.Unmarshal(snap["messages"], &messages)
		if len(messages) != 1 || messages[0].Text != "group" {
			t.Fatalf("unreadable chat in snapshot for %s: %+v", clients[i].Account, messages)
		}
	}
	if !r.Submit(clients[2], Message{Type: "chat.history", Payload: json.RawMessage(`{"before":"message-2"}`)}) {
		t.Fatal("history request failed")
	}
	history := recv(t, clients[2])
	var older []ChatMessage
	json.Unmarshal(history["messages"], &older)
	if len(older) != 0 {
		t.Fatalf("history leaked private message: %+v", older)
	}
	if !r.SetPerms(Perms{Defaults: map[string]bool{CapChat: false, CapChatPrivate: false}}) {
		t.Fatal("permission update failed")
	}
	for _, c := range clients[:3] {
		recv(t, c)
	}
	for _, payload := range []string{`{"text":"group blocked"}`, `{"text":"private blocked","to":["b"]}`} {
		r.Submit(clients[0], Message{Type: "chat.send", Payload: json.RawMessage(payload)})
		denial := recv(t, clients[0])
		var message string
		json.Unmarshal(denial["error"], &message)
		if !strings.HasPrefix(message, "permission denied: chat") {
			t.Fatalf("wrong capability denial: %s", message)
		}
	}
	if !r.Submit(clients[3], Message{Type: "chat.send", Payload: json.RawMessage(`{"text":"DM bypass","to":["b"]}`)}) {
		t.Fatal("DM send failed")
	}
	if got := recv(t, clients[1]); string(got["type"]) != `"chat.message"` {
		t.Fatalf("DM bypass delivery failed: %v", got)
	}
	if got := recv(t, clients[3]); string(got["type"]) != `"chat.message"` {
		t.Fatalf("DM sender did not receive private message: %v", got)
	}
	for _, i := range []int{0, 2} {
		select {
		case b := <-clients[i].Send:
			t.Fatalf("DM private message leaked: %s", b)
		default:
		}
	}
	if !r.Submit(clients[3], Message{Type: "chat.send", Payload: json.RawMessage(`{"text":"DM group bypass"}`)}) {
		t.Fatal("DM group send failed")
	}
	for _, client := range clients {
		got := recv(t, client)
		var message ChatMessage
		if err := json.Unmarshal(got["message"], &message); err != nil || message.Text != "DM group bypass" {
			t.Fatalf("DM group bypass delivery: %+v err=%v", message, err)
		}
	}
	for _, client := range clients {
		r.Leave(client)
	}
}

func TestPlayersCannotUseDMOnlyCombatActions(t *testing.T) {
	state := Empty()
	state.Combat = Combat{Round: 1, Active: "mine", Entries: []Entry{{ID: "mine", Name: "Mine", Init: 10, Owner: "player"}, {ID: "other", Name: "Other", Init: 10, Owner: "other"}}}
	r := New("campaign", state, &memoryStore{})
	go r.Run(context.Background())
	player := &Client{Role: Player, Account: "player", Send: make(chan []byte, 8), Done: make(chan struct{})}
	r.Join(player)
	<-player.Send
	for _, msg := range []Message{
		{Type: "combat.move", Payload: json.RawMessage(`{"id":"mine","dir":1}`)},
		{Type: "combat.clear", Payload: json.RawMessage(`{}`)},
		{Type: "combat.turn", Payload: json.RawMessage(`{"action":"start"}`)},
		{Type: "combat.turn", Payload: json.RawMessage(`{"action":"prev"}`)},
		{Type: "combat.turn", Payload: json.RawMessage(`{"action":"end"}`)},
	} {
		r.Submit(player, msg)
		var response map[string]string
		if err := json.Unmarshal(<-player.Send, &response); err != nil || response["type"] != "error" || response["for"] != msg.Type {
			t.Fatalf("%s was not rejected: %v %v", msg.Type, response, err)
		}
	}
	r.Leave(player)
}

func TestDMIsNotRestrictedByPlayerPermissions(t *testing.T) {
	state := Empty()
	state.Tokens["hero"] = Token{ID: "hero", Name: "Hero"}
	r := NewWithRolls("campaign", state, nil, Perms{Defaults: map[string]bool{CapTokenMove: false, CapDiceRoll: false, CapCombat: false}}, &memoryStore{})
	go r.Run(context.Background())
	dm := &Client{Role: DM, Account: "dm", Send: make(chan []byte, 4), Done: make(chan struct{})}
	r.Join(dm)
	<-dm.Send
	r.Submit(dm, Message{Type: "token.move", Payload: json.RawMessage(`{"id":"hero","x":5,"y":6}`)})
	var response map[string]any
	if err := json.Unmarshal(<-dm.Send, &response); err != nil || response["type"] != "event" {
		t.Fatalf("DM action was denied: %v %v", response, err)
	}
	r.Leave(dm)
}

func TestPlayerReceivesMapAndPassThroughEvents(t *testing.T) {
	r, clients := startTestRoom(t, 2)
	dm, player := clients[0], clients[1]
	next := func() (string, map[string]any) {
		select {
		case b := <-player.Send:
			var e struct {
				Change struct {
					Type    string         `json:"type"`
					Payload map[string]any `json:"payload"`
				} `json:"change"`
			}
			_ = json.Unmarshal(b, &e)
			return e.Change.Type, e.Change.Payload
		case <-time.After(time.Second):
			t.Fatal("player got no event")
		}
		return "", nil
	}
	_ = r.Submit(dm, Message{Type: "map.set", Payload: json.RawMessage(`{"url":"/m.png","width":100,"height":100,"grid":10}`)})
	if typ, p := next(); typ != "view.set" || p["map"].(map[string]any)["url"] != "/m.png" || p["drawings"] == nil {
		t.Fatalf("map change not in player view: %s %v", typ, p)
	}
	_ = r.Submit(dm, Message{Type: "asset.add", Payload: json.RawMessage(`{"id":"p","asset_id":"prop","image":"/forged","x":1,"y":1,"width":1,"height":1}`)})
	// No token lights the cell, so the player view has no placement.
	if typ, p := next(); typ != "view.set" || len(p["assets"].(map[string]any)) != 0 || p["walls"] != nil {
		t.Fatalf("dark placement or walls reached the player: %s %v", typ, p)
	}
	_ = r.Submit(dm, Message{Type: "token.add", Payload: json.RawMessage(`{"id":"lib","name":"Lib","asset_id":"token","image":"/forged"}`)})
	for _, bad := range []string{`{"id":"x","asset_id":"map","width":1,"height":1}`, `{"id":"y","image":"/forged","kind":"prop","width":1,"height":1}`} {
		_ = r.Submit(dm, Message{Type: "asset.add", Payload: json.RawMessage(bad)})
	}
	_ = r.Submit(dm, Message{Type: "sync"})
	time.Sleep(100 * time.Millisecond)
	store := r.store.(*memoryStore)
	store.mu.Lock()
	defer store.mu.Unlock()
	if store.state.Tokens["lib"].Image != "/img/token" {
		t.Fatalf("token asset image not resolved: %+v", store.state.Tokens["lib"])
	}
	if a := store.state.Assets["p"]; a.Image != "/img/prop" || a.Kind != "prop" {
		t.Fatalf("placement did not get the server image: %+v", a)
	}
	if len(store.state.Assets) != 1 {
		t.Fatalf("map kind or missing asset_id was placed: %v", r.state.Assets)
	}
	for _, c := range clients {
		r.Leave(c)
	}
}

func TestMeasurementsBroadcastJoinClearAndDisconnect(t *testing.T) {
	state := Empty()
	state.Map = &Map{URL: "map", Width: 100, Height: 100, Grid: 10, FeetPerGrid: 5}
	r := New("campaign", state, &memoryStore{})
	go r.Run(context.Background())
	dm := &Client{Role: DM, Account: "dm", DisplayName: "DM", Send: make(chan []byte, 16), Done: make(chan struct{})}
	player := &Client{Role: Player, Account: "player", DisplayName: "Aria", Send: make(chan []byte, 16), Done: make(chan struct{})}
	r.Join(dm)
	r.Join(player)
	<-dm.Send
	<-player.Send
	set := Message{Type: "measure.set", Payload: json.RawMessage(`{"kind":"line","points":[[5,5],[25,25]]}`)}
	r.Submit(dm, set)
	dmMeasurement := expectMessage(t, dm, "measure.set")["measurement"].(map[string]any)
	expectMessage(t, player, "measure.set")
	r.Submit(dm, set)
	updatedDM := expectMessage(t, dm, "measure.set")["measurement"].(map[string]any)
	expectMessage(t, player, "measure.set")
	if updatedDM["id"] != dmMeasurement["id"] {
		t.Fatal("server changed a connection's measurement ID during an update")
	}
	r.Submit(player, set)
	playerMeasurement := expectMessage(t, dm, "measure.set")["measurement"].(map[string]any)
	expectMessage(t, player, "measure.set")
	if playerMeasurement["id"] == dmMeasurement["id"] {
		t.Fatal("server reused a measurement ID across connections")
	}
	r.Submit(player, Message{Type: "measure.clear", Payload: json.RawMessage(`{}`)})
	if got := expectMessage(t, dm, "measure.clear"); got["id"] != playerMeasurement["id"] {
		t.Fatalf("player clear removed the wrong measurement: %v", got)
	}
	expectMessage(t, player, "measure.clear")
	late := &Client{Role: Player, Account: "late", DisplayName: "Bram", Send: make(chan []byte, 16), Done: make(chan struct{})}
	r.Join(late)
	<-late.Send
	expectMessage(t, late, "measure.set")
	r.Submit(dm, Message{Type: "measure.set", Payload: json.RawMessage(`{"kind":"line","points":[[5,5],[101,5]]}`)})
	expectMessage(t, dm, "error")
	select {
	case b := <-player.Send:
		t.Fatalf("invalid measurement broadcast: %s", b)
	case <-time.After(20 * time.Millisecond):
	}
	r.Submit(dm, Message{Type: "measure.clear", Payload: json.RawMessage(`{}`)})
	expectMessage(t, dm, "measure.clear")
	expectMessage(t, player, "measure.clear")
	expectMessage(t, late, "measure.clear")
	r.Submit(dm, set)
	expectMessage(t, dm, "measure.set")
	expectMessage(t, player, "measure.set")
	expectMessage(t, late, "measure.set")
	r.Submit(dm, Message{Type: "map.set", Payload: json.RawMessage(`{"url":"new","width":100,"height":100,"grid":10,"feetPerGrid":5}`)})
	expectMessage(t, dm, "measure.clear")
	expectMessage(t, player, "measure.clear")
	expectMessage(t, late, "measure.clear")
	expectMessage(t, dm, "event")
	expectMessage(t, player, "event")
	expectMessage(t, late, "event")
	r.Submit(dm, set)
	expectMessage(t, dm, "measure.set")
	expectMessage(t, player, "measure.set")
	expectMessage(t, late, "measure.set")
	r.Leave(dm)
	expectMessage(t, player, "measure.clear")
	expectMessage(t, late, "measure.clear")
	r.Leave(player)
	r.Leave(late)
}

func expectMessage(t *testing.T, c *Client, kind string) map[string]any {
	t.Helper()
	select {
	case b := <-c.Send:
		var got map[string]any
		if err := json.Unmarshal(b, &got); err != nil || got["type"] != kind {
			t.Fatalf("want %s, got %s (%v)", kind, b, err)
		}
		return got
	case <-time.After(time.Second):
		t.Fatalf("timeout waiting for %s", kind)
		return nil
	}
}

func expectMessageTypes(t *testing.T, c *Client, kinds ...string) {
	t.Helper()
	want := make(map[string]bool, len(kinds))
	for _, kind := range kinds {
		want[kind] = true
	}
	for len(want) > 0 {
		select {
		case b := <-c.Send:
			var got map[string]any
			if err := json.Unmarshal(b, &got); err != nil || !want[got["type"].(string)] {
				t.Fatalf("unexpected message %s (%v)", b, err)
			}
			delete(want, got["type"].(string))
		case <-time.After(time.Second):
			t.Fatalf("timeout waiting for messages: %v", want)
		}
	}
}

func TestPlayerMapMeasurePermission(t *testing.T) {
	state := Empty()
	state.Map = &Map{URL: "map", Width: 100, Height: 100, Grid: 10, FeetPerGrid: 5}
	r := NewWithRolls("campaign", state, nil, Perms{Defaults: map[string]bool{CapMapMeasure: false}}, &memoryStore{})
	go r.Run(context.Background())
	p := &Client{Role: Player, Account: "p", DisplayName: "Player", Send: make(chan []byte, 4), Done: make(chan struct{})}
	r.Join(p)
	<-p.Send
	r.Submit(p, Message{Type: "measure.set", Payload: json.RawMessage(`{"kind":"line","points":[[5,5],[15,5]]}`)})
	got := expectMessage(t, p, "error")
	if got["error"] != "permission denied: map.measure" {
		t.Fatalf("wrong denial: %v", got)
	}
	r.Leave(p)
}

func TestDrawingBroadcastAndPersistence(t *testing.T) {
	store := &memoryStore{}
	r := New("c", Empty(), store)
	ctx, cancel := context.WithCancel(context.Background())
	go r.Run(ctx)
	dm := &Client{Role: DM, Account: "dm", Send: make(chan []byte, 16), Done: make(chan struct{})}
	pl := &Client{Role: Player, Account: "p", Send: make(chan []byte, 16), Done: make(chan struct{})}
	for _, c := range []*Client{dm, pl} {
		r.Join(c)
		<-c.Send
	}
	r.Submit(pl, Message{Type: "drawing.add", Payload: json.RawMessage(`{"id":"n","kind":"text","color":"#f5f5f5","x":1,"y":2,"text":"hi"}`)})
	for _, c := range []*Client{dm, pl} {
		select {
		case b := <-c.Send:
			if !strings.Contains(string(b), `"drawing.add"`) {
				t.Fatalf("unexpected: %s", b)
			}
		case <-time.After(time.Second):
			t.Fatal("no broadcast")
		}
	}
	cancel()
	<-r.done
	store.mu.Lock()
	defer store.mu.Unlock()
	if len(store.state.Drawings) != 1 {
		t.Fatalf("not persisted: %+v", store.state)
	}
	b, _ := json.Marshal(store.state)
	var back State
	if json.Unmarshal(b, &back) != nil || len(back.Drawings) != 1 {
		t.Fatal("snapshot JSON roundtrip lost drawings")
	}
}

func newDiceClient(r *Room, role Role, account, name string) *Client {
	c := &Client{Role: role, Account: account, DisplayName: name, Send: make(chan []byte, 256), Done: make(chan struct{})}
	r.Join(c)
	<-c.Send
	return c
}

func recv(t *testing.T, c *Client) map[string]json.RawMessage {
	t.Helper()
	select {
	case b := <-c.Send:
		var m map[string]json.RawMessage
		if err := json.Unmarshal(b, &m); err != nil {
			t.Fatal(err)
		}
		return m
	case <-time.After(time.Second):
		t.Fatal("no message")
	}
	return nil
}

func TestHiddenRollGoesOnlyToDMsAndPlayersGetSecretNotice(t *testing.T) {
	store := &diceMemoryStore{}
	r := New("campaign-a", Empty(), store)
	go r.Run(context.Background())
	dm := newDiceClient(r, DM, "dm", "Dee")
	dm2 := newDiceClient(r, DM, "dm2", "Dom")
	player := newDiceClient(r, Player, "p", "Pia")
	r.Submit(dm, Message{Type: "dice.roll", Payload: json.RawMessage(`{"expression":"d20","faces":[17],"hidden":true}`)})
	for _, c := range []*Client{dm, dm2} {
		m := recv(t, c)
		var typ string
		json.Unmarshal(m["type"], &typ)
		if typ != "dice.roll" {
			t.Fatalf("dm got %s", typ)
		}
	}
	m := recv(t, player)
	var typ, name string
	json.Unmarshal(m["type"], &typ)
	json.Unmarshal(m["roller_name"], &name)
	if typ != "dice.secret" || name != "Dee" || m["roll"] != nil {
		t.Fatalf("player got %v", m)
	}
	if len(store.rolls) != 1 || !store.rolls[0].Hidden {
		t.Fatalf("hidden flag not saved: %+v", store.rolls)
	}
	// Snapshots hide the roll from players and show it to DMs.
	for role, want := range map[Role]int{Player: 0, DM: 1} {
		loaded := NewWithRolls("campaign-a", Empty(), store.rolls, Perms{}, store)
		go loaded.Run(context.Background())
		c := &Client{Role: role, Account: "x", Send: make(chan []byte, 4), Done: make(chan struct{})}
		loaded.Join(c)
		var snap struct{ Rolls []DiceRoll }
		json.Unmarshal(<-c.Send, &snap)
		if len(snap.Rolls) != want {
			t.Fatalf("%s snapshot rolls=%d want %d", role, len(snap.Rolls), want)
		}
	}
}

func TestPlayerCannotRollHidden(t *testing.T) {
	store := &diceMemoryStore{}
	r := New("campaign-a", Empty(), store)
	go r.Run(context.Background())
	player := newDiceClient(r, Player, "p", "Pia")
	r.Submit(player, Message{Type: "dice.roll", Payload: json.RawMessage(`{"expression":"d20","faces":[17],"hidden":true}`)})
	m := recv(t, player)
	if string(m["type"]) != `"error"` || len(store.rolls) != 0 {
		t.Fatalf("got %v saved %d", m, len(store.rolls))
	}
}

func TestDiceHistoryPagesAndHidesSecretsFromPlayers(t *testing.T) {
	store := &diceMemoryStore{}
	for i := 1; i <= 120; i++ {
		store.rolls = append(store.rolls, DiceRoll{ID: fmt.Sprintf("r%03d", i), Expression: "1d20", Dice: []int{i%20 + 1}, Total: i%20 + 1, Hidden: i%10 == 0})
	}
	r := NewWithRolls("campaign-a", Empty(), store.rolls[70:], Perms{}, store)
	go r.Run(context.Background())
	dm := newDiceClient(r, DM, "dm", "Dee")
	player := newDiceClient(r, Player, "p", "Pia")
	page := func(c *Client, before string) (ids []string, more bool) {
		r.Submit(c, Message{Type: "dice.history", Payload: json.RawMessage(`{"before":"` + before + `"}`)})
		m := recv(t, c)
		var rolls []DiceRoll
		json.Unmarshal(m["rolls"], &rolls)
		json.Unmarshal(m["more"], &more)
		for _, roll := range rolls {
			ids = append(ids, roll.ID)
		}
		return
	}
	ids, more := page(dm, "r071")
	if len(ids) != 50 || !more || ids[0] != "r021" || ids[49] != "r070" {
		t.Fatalf("dm page1 %d more=%v %v", len(ids), more, ids)
	}
	ids, more = page(dm, "r021")
	if len(ids) != 20 || more || ids[0] != "r001" {
		t.Fatalf("dm page2 %d more=%v", len(ids), more)
	}
	ids, _ = page(player, "r071")
	for _, id := range ids {
		var n int
		fmt.Sscanf(id, "r%d", &n)
		if n%10 == 0 {
			t.Fatalf("player saw hidden roll %s", id)
		}
	}
	if len(ids) != 50 {
		t.Fatalf("player page len %d", len(ids))
	}
	r.Submit(player, Message{Type: "dice.history", Payload: json.RawMessage(`{}`)})
	if m := recv(t, player); string(m["type"]) != `"error"` {
		t.Fatalf("missing before accepted: %v", m)
	}
}

func TestPointersBroadcastReplayClearPermissionsAndMapChange(t *testing.T) {
	r, clients := startTestRoom(t, 2)
	dm, player := clients[0], clients[1]
	r.Submit(dm, Message{Type: "map.set", Payload: json.RawMessage(`{"url":"map","width":100,"height":80,"grid":10}`)})
	expectMessage(t, dm, "event")
	expectMessage(t, player, "event")
	before := r.state.Rev
	r.Submit(player, Message{Type: "pointer.set", Payload: json.RawMessage(`{"x":20,"y":30}`)})
	set := expectMessage(t, dm, "pointer.set")
	pointer := set["pointer"].(map[string]any)
	if pointer["name"] != player.DisplayName || pointer["role"] != "player" || pointer["account"] != player.Account || pointer["color"] == dmPointerColor {
		t.Fatalf("bad player pointer: %#v", pointer)
	}
	select {
	case <-player.Send:
		t.Fatal("pointer echoed to sender")
	case <-time.After(50 * time.Millisecond):
	}
	id := pointer["id"]
	r.Submit(player, Message{Type: "pointer.set", Payload: json.RawMessage(`{"x":40,"y":50}`)})
	updated := expectMessage(t, dm, "pointer.set")["pointer"].(map[string]any)
	if updated["id"] != id {
		t.Fatalf("pointer ID changed on update: %v != %v", updated["id"], id)
	}
	if r.state.Rev != before {
		t.Fatal("pointer changed room revision")
	}
	late := &Client{Role: Player, Account: "late", DisplayName: "Late", Send: make(chan []byte, 128), Done: make(chan struct{})}
	r.Join(late)
	<-late.Send
	replay := expectMessage(t, late, "pointer.set")["pointer"].(map[string]any)
	if replay["id"] != id {
		t.Fatalf("replayed pointer id %v, want %v", replay["id"], id)
	}
	perms := Perms{Defaults: map[string]bool{CapMapPointer: false}, Overrides: map[string]map[string]bool{}}
	r.SetPerms(perms)
	expectMessage(t, dm, "pointer.clear")
	expectMessageTypes(t, player, "pointer.clear", "perms")
	expectMessageTypes(t, late, "pointer.clear", "perms")
	r.Submit(player, Message{Type: "pointer.set", Payload: json.RawMessage(`{"x":20,"y":30}`)})
	if got := expectMessage(t, player, "error")["error"]; got != "permission denied: map.pointer" {
		t.Fatalf("permission error %v", got)
	}
	r.SetPerms(Perms{})
	expectMessage(t, player, "perms")
	r.Submit(dm, Message{Type: "pointer.set", Payload: json.RawMessage(`{"x":10,"y":10}`)})
	dmPointer := expectMessage(t, player, "pointer.set")["pointer"].(map[string]any)
	if dmPointer["role"] != "dm" || dmPointer["color"] != dmPointerColor {
		t.Fatalf("bad DM pointer: %#v", dmPointer)
	}
	r.Submit(dm, Message{Type: "pointer.clear", Payload: json.RawMessage(`{}`)})
	if got := expectMessage(t, player, "pointer.clear")["id"]; got != dmPointer["id"] {
		t.Fatalf("clear id %v", got)
	}
	select {
	case <-dm.Send:
		t.Fatal("clear echoed to sender")
	case <-time.After(50 * time.Millisecond):
	}
}

func TestPointerConnectionsClearOnLeaveAndMapSet(t *testing.T) {
	r, clients := startTestRoom(t, 2)
	dm, first := clients[0], clients[1]
	r.Submit(dm, Message{Type: "map.set", Payload: json.RawMessage(`{"url":"map","width":100,"height":80,"grid":10}`)})
	expectMessage(t, dm, "event")
	expectMessage(t, first, "event")
	r.Submit(first, Message{Type: "pointer.set", Payload: json.RawMessage(`{"x":20,"y":20}`)})
	firstPointer := expectMessage(t, dm, "pointer.set")["pointer"].(map[string]any)
	second := &Client{Role: Player, Account: first.Account, DisplayName: first.DisplayName, Send: make(chan []byte, 128), Done: make(chan struct{})}
	r.Join(second)
	<-second.Send
	secondPointer := expectMessage(t, second, "pointer.set")["pointer"].(map[string]any)
	r.Submit(second, Message{Type: "pointer.set", Payload: json.RawMessage(`{"x":30,"y":30}`)})
	secondPointer = expectMessage(t, dm, "pointer.set")["pointer"].(map[string]any)
	if firstPointer["id"] == secondPointer["id"] || firstPointer["account"] != secondPointer["account"] {
		t.Fatalf("connection pointers: %#v %#v", firstPointer, secondPointer)
	}
	r.Leave(first)
	if got := expectMessage(t, dm, "pointer.clear")["id"]; got != firstPointer["id"] {
		t.Fatalf("disconnect clear id %v", got)
	}
	r.Submit(dm, Message{Type: "map.set", Payload: json.RawMessage(`{"url":"next","width":100,"height":80,"grid":10}`)})
	if got := expectMessage(t, dm, "pointer.clear")["id"]; got != secondPointer["id"] {
		t.Fatalf("map clear id %v", got)
	}
	expectMessage(t, dm, "event")
}

func TestDrawingCapability(t *testing.T) {
	if !(Perms{}).Allowed("p", CapDrawing) {
		t.Fatal("drawing must be allowed by default")
	}
	r := NewWithRolls("c", Empty(), nil, Perms{Defaults: map[string]bool{CapDrawing: false}}, &memoryStore{})
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	go r.Run(ctx)
	note := json.RawMessage(`{"id":"n","kind":"text","color":"#f5f5f5","x":1,"y":2,"text":"hi"}`)
	player := &Client{Role: Player, Account: "p", Send: make(chan []byte, 16), Done: make(chan struct{})}
	dm := &Client{Role: DM, Account: "dm", Send: make(chan []byte, 16), Done: make(chan struct{})}
	for _, c := range []*Client{player, dm} {
		r.Join(c)
		expectMessage(t, c, "snapshot")
	}
	r.Submit(player, Message{Type: "drawing.add", Payload: note})
	if got := expectMessage(t, player, "error")["error"]; got != "permission denied: drawing" {
		t.Fatalf("error=%v, want permission denied: drawing", got)
	}
	r.Submit(dm, Message{Type: "drawing.add", Payload: note})
	expectMessage(t, dm, "event")
}

func TestPlayerGetsPlacementOnlyWhenACellUnderItIsVisible(t *testing.T) {
	state := Empty()
	state.Map = &Map{URL: "map", Width: 200, Height: 60, Grid: 10}
	state.Tokens["scout"] = Token{ID: "scout", Name: "Scout", X: 10, Y: 10, OwnerAccountID: "owner", VisionRadius: 2}
	r := New("campaign", state, &memoryStore{})
	go r.Run(context.Background())
	dm := &Client{Role: DM, Account: "dm", Send: make(chan []byte, 16), Done: make(chan struct{})}
	owner := &Client{Role: Player, Account: "owner", Send: make(chan []byte, 16), Done: make(chan struct{})}
	for _, c := range []*Client{dm, owner} {
		r.Join(c)
		<-c.Send
	}
	assets := func() (string, map[string]any) {
		<-dm.Send
		var e struct {
			Change struct {
				Type    string `json:"type"`
				Payload struct {
					Assets map[string]any `json:"assets"`
				} `json:"payload"`
			} `json:"change"`
		}
		select {
		case b := <-owner.Send:
			if err := json.Unmarshal(b, &e); err != nil {
				t.Fatal(err)
			}
			if strings.Contains(string(b), "walls") {
				t.Fatalf("walls reached the player: %s", b)
			}
		case <-time.After(time.Second):
			t.Fatal("player got no event")
		}
		return e.Change.Type, e.Change.Payload.Assets
	}
	r.Submit(dm, Message{Type: "asset.add", Payload: json.RawMessage(`{"id":"chest","asset_id":"prop","x":155,"y":15,"size":1}`)})
	if typ, got := assets(); typ != "view.set" || len(got) != 0 {
		t.Fatalf("dark placement reached the player: %s %v", typ, got)
	}
	r.Submit(dm, Message{Type: "token.move", Payload: json.RawMessage(`{"id":"scout","x":150,"y":10}`)})
	if typ, got := assets(); typ != "view.set" || got["chest"] == nil {
		t.Fatalf("lit placement missing from the player view: %s %v", typ, got)
	}
	r.Submit(dm, Message{Type: "asset.remove", Payload: json.RawMessage(`{"id":"chest"}`)})
	if typ, got := assets(); typ != "view.set" || len(got) != 0 {
		t.Fatalf("removed placement stayed in the player view: %s %v", typ, got)
	}
	for _, c := range []*Client{dm, owner} {
		r.Leave(c)
	}
}

func TestPlayerGetsNoFogShapes(t *testing.T) {
	state := Empty()
	state.Map = &Map{URL: "map", Width: 200, Height: 60, Grid: 10}
	state.Tokens["scout"] = Token{ID: "scout", Name: "Scout", X: 10, Y: 10, OwnerAccountID: "owner", VisionRadius: 2}
	state.Fog = []Fog{{ID: "vault", Mode: "hide", Shape: "rect", Points: [][]float64{{150, 0}, {200, 60}}}}
	r := New("campaign", state, &memoryStore{})
	go r.Run(context.Background())
	dm := &Client{Role: DM, Account: "dm", Send: make(chan []byte, 16), Done: make(chan struct{})}
	owner := &Client{Role: Player, Account: "owner", Send: make(chan []byte, 16), Done: make(chan struct{})}
	r.Join(dm)
	<-dm.Send
	r.Join(owner)
	var snap struct {
		State struct {
			Fog []Fog `json:"fog"`
		} `json:"state"`
	}
	if err := json.Unmarshal(<-owner.Send, &snap); err != nil || snap.State.Fog == nil || len(snap.State.Fog) != 0 {
		t.Fatalf("player snapshot fog: %+v %v", snap.State.Fog, err)
	}
	r.Submit(dm, Message{Type: "fog.add", Payload: json.RawMessage(`{"id":"crypt","mode":"hide","shape":"rect","points":[[100,0],[140,60]]}`)})
	<-dm.Send
	select {
	case b := <-owner.Send:
		var e struct {
			Change struct {
				Type    string `json:"type"`
				Payload struct {
					Fog []Fog `json:"fog"`
				} `json:"payload"`
			} `json:"change"`
		}
		if err := json.Unmarshal(b, &e); err != nil || e.Change.Type != "view.set" || e.Change.Payload.Fog == nil || len(e.Change.Payload.Fog) != 0 {
			t.Fatalf("player fog update: %s %v", b, err)
		}
	case <-time.After(time.Second):
		t.Fatal("player got no event")
	}
	for _, c := range []*Client{dm, owner} {
		r.Leave(c)
	}
}

func TestMessageRateLimit(t *testing.T) {
	r := New("c", Empty(), &memoryStore{})
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	go r.Run(ctx)
	dm := &Client{Role: DM, Account: "dm", Send: make(chan []byte, 16), Done: make(chan struct{})}
	r.Join(dm)
	<-dm.Send
	// measure.clear with no active measurement sends nothing back.
	// Flood far past the 16-message send buffer: only one error is queued.
	for i := 0; i < msgBurst+100; i++ {
		r.Submit(dm, Message{Type: "measure.clear", Payload: json.RawMessage(`{}`)})
	}
	got := expectMessage(t, dm, "error")
	if got["error"] != "rate limited" || got["for"] != "measure.clear" {
		t.Fatalf("got %v", got)
	}
	// Reads do not count, and the client stays connected.
	r.Submit(dm, Message{Type: "sync", Payload: json.RawMessage(`{}`)})
	expectMessage(t, dm, "snapshot")
	select {
	case <-dm.Done:
		t.Fatal("rate limited client was disconnected")
	default:
	}
	// History reads query the database, so they count.
	p := &Client{Role: Player, Account: "p", Send: make(chan []byte, msgBurst+8), Done: make(chan struct{})}
	r.Join(p)
	<-p.Send
	for i := 0; i <= msgBurst; i++ {
		r.Submit(p, Message{Type: "chat.history", Payload: json.RawMessage(`{}`)})
	}
	for i := 0; i < msgBurst; i++ {
		expectMessage(t, p, "error")
	}
	if got := expectMessage(t, p, "error"); got["error"] != "rate limited" {
		t.Fatalf("chat.history over the budget: got %v", got)
	}
}

func TestMapSetLoadsAssetWallsForDMOnly(t *testing.T) {
	r, clients := startTestRoom(t, 2)
	dm, player := clients[0], clients[1]
	event := func(c *Client) (string, string) {
		t.Helper()
		for {
			select {
			case b := <-c.Send:
				var e struct {
					Type   string `json:"type"`
					Change struct {
						Type string `json:"type"`
					} `json:"change"`
				}
				_ = json.Unmarshal(b, &e)
				if e.Type == "event" {
					return e.Change.Type, string(b)
				}
			case <-time.After(time.Second):
				t.Fatal("no event")
			}
		}
	}
	walls := func() []Wall {
		r.Submit(dm, Message{Type: "sync", Payload: json.RawMessage(`{}`)})
		got := expectMessage(t, dm, "snapshot")
		b, _ := json.Marshal(got["state"].(map[string]any)["walls"])
		var w []Wall
		_ = json.Unmarshal(b, &w)
		return w
	}
	// A client walls field is ignored. Only the asset brings walls.
	r.Submit(dm, Message{Type: "map.set", Payload: json.RawMessage(`{"asset_id":"walled","width":200,"height":200,"grid":10,"walls":[{"id":"x","x1":0,"y1":0,"x2":1,"y2":1}]}`)})
	if typ, b := event(dm); typ != "map.set" || !strings.Contains(b, `"walls":[{"id":"map-0","x1":100,"y1":0,"x2":100,"y2":200}`) {
		t.Fatalf("DM event lacks the asset walls: %s %s", typ, b)
	}
	if typ, b := event(player); typ != "view.set" || strings.Contains(b, "walls") {
		t.Fatalf("walls reached the player: %s %s", typ, b)
	}
	if w := walls(); len(w) != 2 || w[1] != (Wall{ID: "map-1", X1: 0, Y1: 100, X2: 50, Y2: 100}) {
		t.Fatalf("room walls = %+v", w)
	}
	r.Submit(dm, Message{Type: "map.set", Payload: json.RawMessage(`{"asset_id":"walled","width":200,"height":200,"grid":10,"importWalls":false}`)})
	event(dm)
	if w := walls(); len(w) != 0 {
		t.Fatalf("importWalls false loaded walls: %+v", w)
	}
	r.Submit(dm, Message{Type: "map.set", Payload: json.RawMessage(`{"url":"/m.png","width":200,"height":200,"grid":10,"walls":[{"id":"x","x1":0,"y1":0,"x2":1,"y2":1}]}`)})
	event(dm)
	if w := walls(); len(w) != 0 {
		t.Fatalf("client walls loaded: %+v", w)
	}
	for _, c := range clients {
		r.Leave(c)
	}
}

func TestSheetRollBroadcastPublishesCommittedRollsOnce(t *testing.T) {
	store := &diceMemoryStore{}
	r := New("campaign-a", Empty(), store)
	go r.Run(context.Background())
	dm := newDiceClient(r, DM, "dm", "Dee")
	player := newDiceClient(r, Player, "p", "Pia")
	details := &SheetDetails{SheetID: "s1", CharacterName: "Hero", Selector: "skill/stealth", Label: "Stealth", Modifiers: []SheetModifier{{Label: "Dexterity", Value: 3}}}
	commit := func(hidden bool) (DiceRoll, error) {
		return r.CommitRoll(context.Background(), func(ctx context.Context) (DiceRoll, error) {
			return store.SaveDiceRoll(ctx, "campaign-a", DiceRoll{RollerAccountID: "p", RollerName: "Pia", Expression: "1d20+3", Dice: []int{11}, Modifier: 3, Total: 14, Hidden: hidden, SheetDetails: details})
		})
	}
	public, err := commit(false)
	if err != nil {
		t.Fatal(err)
	}
	for _, c := range []*Client{dm, player} {
		m := recv(t, c)
		var roll DiceRoll
		json.Unmarshal(m["roll"], &roll)
		if string(m["type"]) != `"dice.roll"` || roll.ID != public.ID || roll.SheetDetails == nil || roll.SheetDetails.Label != "Stealth" {
			t.Fatalf("public sheet roll: %v", m)
		}
	}
	if _, err = commit(true); err != nil {
		t.Fatal(err)
	}
	if m := recv(t, dm); string(m["type"]) != `"dice.roll"` {
		t.Fatalf("DM hidden: %v", m)
	}
	if m := recv(t, player); string(m["type"]) != `"dice.secret"` || m["roll"] != nil {
		t.Fatalf("player hidden: %v", m)
	}
	// A failed commit publishes nothing.
	if _, err = r.CommitRoll(context.Background(), func(context.Context) (DiceRoll, error) { return DiceRoll{}, errors.New("stale") }); err == nil {
		t.Fatal("failed commit returned no error")
	}
	for _, c := range []*Client{dm, player} {
		select {
		case b := <-c.Send:
			t.Fatalf("failed commit sent %s", b)
		case <-time.After(40 * time.Millisecond):
		}
	}
	// A reconnecting client gets the cached sheet roll in its snapshot. Players do not get the hidden one.
	for role, want := range map[Role]int{Player: 1, DM: 2} {
		c := &Client{Role: role, Account: "again", Send: make(chan []byte, 8), Done: make(chan struct{})}
		r.Join(c)
		var snap struct{ Rolls []DiceRoll }
		json.Unmarshal(<-c.Send, &snap)
		if len(snap.Rolls) != want || snap.Rolls[0].SheetDetails == nil || snap.Rolls[0].ID != public.ID {
			t.Fatalf("%s snapshot: %+v", role, snap.Rolls)
		}
	}
}

func TestSheetRollBroadcastReleasesIdleRoom(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		r := New("campaign", Empty(), &diceMemoryStore{})
		go r.Run(t.Context())
		_, err := r.CommitRoll(t.Context(), func(context.Context) (DiceRoll, error) {
			return DiceRoll{ID: "saved"}, nil
		})
		if err != nil {
			t.Fatal(err)
		}
		select {
		case <-r.done:
		case <-time.After(2 * time.Minute):
			t.Fatal("empty room stayed open after a sheet roll")
		}
	})
}
