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
	u := "ws://127.0.0.1:3111/ws?campaign=" + campaign
	header := http.Header{"Cookie": []string{"session=" + session}, "Origin": []string{"http://127.0.0.1:3110"}}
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
		if !strings.Contains(string(b), `"persisted-smoke-token"`) {
			t.Fatalf("reloaded snapshot lacks smoke token: %s", b)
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
}
