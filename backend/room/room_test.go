package room

import (
	"context"
	"encoding/json"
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
		if e.Change.Type != "token.remove" || e.Change.Payload["id"] != "t" {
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
				Type string `json:"type"`
			} `json:"change"`
		}
		_ = json.Unmarshal(b, &e)
		if e.Change.Type != "token.add" {
			t.Fatalf("unexpected reveal event: %s", b)
		}
	case <-time.After(time.Second):
		t.Fatal("player got no reveal event")
	}
	for _, c := range clients {
		r.Leave(c)
	}
}

func TestFogRemoveBroadcastsToPlayers(t *testing.T) {
	r, clients := startTestRoom(t, 2)
	dm, player := clients[0], clients[1]
	for _, msg := range []Message{
		{Type:"fog.add",Payload:json.RawMessage(`{"id":"f","mode":"hide","shape":"rect","points":[[0,0],[10,10]]}`)},
		{Type:"fog.remove",Payload:json.RawMessage(`{"id":"f"}`)},
	} {
		if !r.Submit(dm,msg) { t.Fatal("submit failed") }
		for _, c := range clients { <-c.Send }
	}
	_ = r.Submit(dm,Message{Type:"fog.add",Payload:json.RawMessage(`{"id":"g","mode":"hide","shape":"rect","points":[[0,0],[10,10]]}`)})
	for _,c := range clients { <-c.Send }
	_ = r.Submit(dm,Message{Type:"fog.remove",Payload:json.RawMessage(`{"id":"g"}`)})
	select { case b:=<-player.Send: if !strings.Contains(string(b),`"fog.remove"`) { t.Fatalf("unexpected event: %s",b) }; case <-time.After(time.Second): t.Fatal("player did not receive fog.remove") }
	for _, c := range clients { r.Leave(c) }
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

	loaded := NewWithRolls("campaign-a", Empty(), store.rolls, store)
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
