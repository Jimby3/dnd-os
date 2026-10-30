//go:build smoke

package main

import (
	"context"
	"encoding/json"
	"net/http"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/coder/websocket"
)

func TestLiveWebSocketSmoke(t *testing.T) {
	campaign, session := os.Getenv("DNDOS_SMOKE_CAMPAIGN"), os.Getenv("DNDOS_SMOKE_SESSION")
	if campaign == "" || session == "" {
		t.Skip("set DNDOS_SMOKE_CAMPAIGN and DNDOS_SMOKE_SESSION")
	}
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	u := "wss://dnd.jimmyohara.com/ws?campaign=" + campaign
	header := http.Header{"Cookie": []string{"session=" + session}, "Origin": []string{"https://dnd.jimmyohara.com"}}
	conn, _, err := websocket.Dial(ctx, u, &websocket.DialOptions{HTTPHeader: header})
	if err != nil {
		t.Fatal(err)
	}
	defer conn.Close(websocket.StatusNormalClosure, "")
	_, b, err := conn.Read(ctx)
	if err != nil {
		t.Fatal(err)
	}
	mode := os.Getenv("DNDOS_SMOKE_MODE")
	if mode == "verify" {
		if !strings.Contains(string(b), `"persisted-smoke-token"`) || !strings.Contains(string(b), `"active":"persisted-smoke-combat"`) {
			t.Fatalf("reloaded snapshot lacks token or active combat: %s", b)
		}
		return
	}
	message := []byte(`{"type":"token.add","payload":{"id":"persisted-smoke-token","name":"smoke","x":4,"y":7}}`)
	if err := conn.Write(ctx, websocket.MessageText, message); err != nil {
		t.Fatal(err)
	}
	_, b, err = conn.Read(ctx)
	if err != nil {
		t.Fatal(err)
	}
	var event struct {
		Type   string `json:"type"`
		Change struct {
			Type    string          `json:"type"`
			Payload json.RawMessage `json:"payload"`
		} `json:"change"`
	}
	if err := json.Unmarshal(b, &event); err != nil {
		t.Fatal(err)
	}
	if event.Type != "event" || event.Change.Type != "token.add" {
		t.Fatalf("unexpected update: %s", b)
	}
	for _, message := range []struct{ body, typ string }{
		{`{"type":"combat.add","payload":{"id":"persisted-smoke-combat","name":"Smoke","init":10}}`, "combat.set"},
		{`{"type":"combat.turn","payload":{"action":"start"}}`, "combat.set"},
	} {
		if err := conn.Write(ctx, websocket.MessageText, []byte(message.body)); err != nil {
			t.Fatal(err)
		}
		_, b, err = conn.Read(ctx)
		if err != nil {
			t.Fatal(err)
		}
		if json.Unmarshal(b, &event) != nil || event.Change.Type != message.typ {
			t.Fatalf("unexpected combat update: %s", b)
		}
	}
}
