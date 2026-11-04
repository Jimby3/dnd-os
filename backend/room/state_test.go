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
	if _, err := Apply(&s, DM, "dm", Message{Type: "fog.add", Payload: json.RawMessage(`{"id":"f","mode":"reveal","shape":"rect","points":[[0,0],[1,1]]}`)}); err != nil {
		t.Fatal(err)
	}
	event, err := Apply(&s, DM, "dm", Message{Type: "fog.remove", Payload: json.RawMessage(`{"id":"f"}`)})
	if err != nil || event.Type != "fog.remove" || len(s.Fog) != 0 {
		t.Fatalf("remove: event=%+v fog=%+v err=%v", event, s.Fog, err)
	}
	if _, err := Apply(&s, DM, "dm", Message{Type: "fog.remove", Payload: json.RawMessage(`{"id":"missing"}`)}); err == nil {
		t.Fatal("unknown fog id accepted")
	}
	if _, err := Apply(&s, Player, "player", Message{Type: "fog.remove", Payload: json.RawMessage(`{"id":"f"}`)}); err == nil {
		t.Fatal("player removed fog")
	}
}

func TestAssetPlacementEvents(t *testing.T) {
	s := Empty()
	add := Message{Type: "asset.add", Payload: json.RawMessage(`{"id":"placement","asset_id":"asset","kind":"effect","image":"/image","x":70,"y":70,"width":1,"height":1}`)}
	if event, err := Apply(&s, DM, "dm", add); err != nil || event.Type != "asset.add" {
		t.Fatalf("add: event=%+v err=%v", event, err)
	}
	if got := s.Assets["placement"]; got.X != 105 || got.Y != 105 {
		t.Fatalf("placement was not grid snapped: %+v", got)
	}
	if _, err := Apply(&s, Player, "player", add); err == nil {
		t.Fatal("player placed an asset")
	}
	if _, err := Apply(&s, DM, "dm", Message{Type: "asset.update", Payload: json.RawMessage(`{"id":"placement","width":2,"height":3}`)}); err != nil {
		t.Fatal(err)
	}
	if p := s.Assets["placement"]; p.Width != 2 || p.Height != 3 {
		t.Fatalf("updated size: %+v", p)
	}
	if _, err := Apply(&s, DM, "dm", Message{Type: "asset.update", Payload: json.RawMessage(`{"id":"placement","width":21}`)}); err == nil {
		t.Fatal("oversized placement accepted")
	}
	if _, err := Apply(&s, DM, "dm", Message{Type: "asset.remove", Payload: json.RawMessage(`{"id":"placement"}`)}); err != nil {
		t.Fatal(err)
	}
	if len(s.Assets) != 0 {
		t.Fatalf("asset placement remains: %+v", s.Assets)
	}
}

func TestAssetPlacementsPersistAndSync(t *testing.T) {
	s := Empty()
	_, err := Apply(&s, DM, "dm", Message{Type: "asset.add", Payload: json.RawMessage(`{"id":"p1","asset_id":"a1","kind":"prop","image":"/asset?a=1","x":70,"y":140,"width":1,"height":1}`)})
	if err != nil {
		t.Fatal(err)
	}
	b, err := json.Marshal(s)
	if err != nil {
		t.Fatal(err)
	}
	var loaded State
	if err = json.Unmarshal(b, &loaded); err != nil {
		t.Fatal(err)
	}
	if got := loaded.For(Player).Assets["p1"]; got.AssetID != "a1" || got.Image != "/asset?a=1" {
		t.Fatalf("player snapshot lost asset: %+v", got)
	}
}
