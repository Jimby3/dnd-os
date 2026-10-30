package room

import (
	"encoding/json"
	"testing"
)

func TestApplyPermissionsAndHiddenFiltering(t *testing.T) {
	s := Empty()
	add := Message{Type: "token.add", Payload: json.RawMessage(`{"id":"hidden","name":"secret","hidden":true}`)}
	if _, err := Apply(&s, DM, "dm", add); err != nil {
		t.Fatal(err)
	}
	if _, ok := s.For(Player).Tokens["hidden"]; ok {
		t.Fatal("hidden token leaked")
	}
	if _, err := Apply(&s, Player, "player", Message{Type: "token.remove", Payload: json.RawMessage(`{"id":"hidden"}`)}); err == nil {
		t.Fatal("player removed token")
	}
	if _, err := Apply(&s, Player, "player", Message{Type: "token.move", Payload: json.RawMessage(`{"id":"hidden","x":1,"y":2}`)}); err == nil {
		t.Fatal("player moved hidden token")
	}
	if _, err := Apply(&s, Player, "player", Message{Type: "sync", Payload: json.RawMessage(`{}`)}); err != nil {
		t.Fatal(err)
	}
}
