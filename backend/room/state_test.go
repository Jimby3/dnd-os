package room

import (
	"encoding/json"
	"strings"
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

func TestDrawings(t *testing.T) {
	s := Empty()
	do := func(role Role, typ, p string) error {
		_, err := Apply(&s, role, "a", Message{Type: typ, Payload: json.RawMessage(p)})
		return err
	}
	stroke := `{"id":"s","kind":"stroke","color":"#e5484d","width":4,"points":[[0,0],[1,1]]}`
	note := `{"id":"n","kind":"text","color":"#f5f5f5","x":5,"y":6,"text":"hi"}`
	if err := do(Player, "drawing.add", stroke); err != nil {
		t.Fatal(err)
	}
	if err := do(DM, "drawing.add", note); err != nil {
		t.Fatal(err)
	}
	for _, bad := range []string{
		stroke, // duplicate
		`{"id":"x","kind":"stroke","color":"red","width":4,"points":[[0,0],[1,1]]}`,
		`{"id":"x","kind":"stroke","color":"#e5484d","width":3,"points":[[0,0],[1,1]]}`,
		`{"id":"x","kind":"stroke","color":"#e5484d","width":4,"points":[[0,0]]}`,
		`{"id":"x","kind":"stroke","color":"#e5484d","width":4,"points":[[0,0],[1]]}`,
		`{"id":"x","kind":"text","color":"#e5484d","x":1,"y":1,"text":"  "}`,
		`{"id":"x","kind":"text","color":"#e5484d","x":1,"y":1,"text":"` + strings.Repeat("a", 201) + `"}`,
		`{"id":"x","kind":"shape","color":"#e5484d"}`,
	} {
		if do(Player, "drawing.add", bad) == nil {
			t.Fatalf("accepted %s", bad)
		}
	}
	big := make([][]float64, maxStrokePoints+1)
	for i := range big {
		big[i] = []float64{0, 0}
	}
	b, _ := json.Marshal(Drawing{ID: "big", Kind: "stroke", Color: "#e5484d", Width: 2, Points: big})
	if do(DM, "drawing.add", string(b)) == nil {
		t.Fatal("oversized stroke accepted")
	}
	if do(Player, "drawing.remove", `{"id":"n"}`) != nil || do(DM, "drawing.remove", `{"id":"n"}`) == nil {
		t.Fatal("remove by player / missing id")
	}
	if err := do(DM, "map.set", `{"url":"u","width":1,"height":1,"grid":0}`); err != nil || len(s.Drawings) != 0 {
		t.Fatalf("map.set did not clear: %v %v", err, s.Drawings)
	}
}
