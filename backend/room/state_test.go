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

func TestFogRemove(t *testing.T) {
	s := Empty()
	if _, err := Apply(&s, DM, "dm", Message{Type:"fog.add", Payload:json.RawMessage(`{"id":"f","mode":"reveal","shape":"rect","points":[[0,0],[1,1]]}`)}); err != nil { t.Fatal(err) }
	event, err := Apply(&s, DM, "dm", Message{Type:"fog.remove", Payload:json.RawMessage(`{"id":"f"}`)})
	if err != nil || event.Type != "fog.remove" || len(s.Fog) != 0 { t.Fatalf("remove: event=%+v fog=%+v err=%v", event, s.Fog, err) }
	if _, err := Apply(&s, DM, "dm", Message{Type:"fog.remove", Payload:json.RawMessage(`{"id":"missing"}`)}); err == nil { t.Fatal("unknown fog id accepted") }
	if _, err := Apply(&s, Player, "player", Message{Type:"fog.remove", Payload:json.RawMessage(`{"id":"f"}`)}); err == nil { t.Fatal("player removed fog") }
}
