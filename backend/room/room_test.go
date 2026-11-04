package room

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"sync"
	"testing"
	"time"
)

type memoryStore struct {
	mu    sync.Mutex
	state State
}

type diceMemoryStore struct {
	mu    sync.Mutex
	rolls []DiceRoll
	fail  bool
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

func (m *memoryStore) ResolveAsset(_ context.Context, _, _, id string) (string, string, error) {
	kinds := map[string]string{"prop": "prop", "map": "map", "token": "token"}
	if kinds[id] == "" {
		return "", "", errors.New("missing")
	}
	return "/img/" + id, kinds[id], nil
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
	if !r.Submit(roller, Message{Type: "dice.roll", Payload: json.RawMessage(`{"expression":"2d6+3"}`)}) {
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
	r.Submit(roller, Message{Type: "dice.roll", Payload: json.RawMessage(`{"expression":"d20"}`)})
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
	if typ, p := next(); typ != "asset.add" || p["image"] != "/img/prop" || p["kind"] != "prop" {
		t.Fatalf("asset event not passed through with server image: %s %v", typ, p)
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
