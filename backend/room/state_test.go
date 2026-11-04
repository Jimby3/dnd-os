package room

import (
	"encoding/json"
	"math"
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

func TestMapFeetPerGridDefaultAndValidation(t *testing.T) {
	var legacy Map
	if err := json.Unmarshal([]byte(`{"url":"map","width":100,"height":100,"grid":10}`), &legacy); err != nil || legacy.FeetPerGrid != 5 {
		t.Fatalf("legacy map=%+v err=%v", legacy, err)
	}
	s := Empty()
	for _, payload := range []string{`{"url":"map","width":100,"height":100,"grid":10,"feetPerGrid":0}`, `{"url":"map","width":100,"height":100,"grid":0,"feetPerGrid":5}`} {
		if _, err := Apply(&s, DM, "dm", Message{Type: "map.set", Payload: json.RawMessage(payload)}); err == nil {
			t.Fatalf("accepted invalid map %s", payload)
		}
	}
	if _, err := Apply(&s, DM, "dm", Message{Type: "map.set", Payload: json.RawMessage(`{"url":"map","width":100,"height":100,"grid":10}`)}); err != nil || s.Map.FeetPerGrid != 5 {
		t.Fatalf("map.set default map=%+v err=%v", s.Map, err)
	}
}

func TestCalculateMeasurement(t *testing.T) {
	m := Map{Width: 100, Height: 100, Grid: 10, FeetPerGrid: 5}
	for _, test := range []struct {
		a, b [2]float64
		want float64
	}{
		{[2]float64{5, 5}, [2]float64{25, 5}, 10},
		{[2]float64{5, 5}, [2]float64{15, 15}, 5},
		{[2]float64{5, 5}, [2]float64{25, 25}, 15},
		{[2]float64{5, 5}, [2]float64{35, 35}, 20},
	} {
		got, err := CalculateMeasurement(m, "line", "id", "owner", [][2]float64{test.a, test.b})
		if err != nil || got.Feet != test.want {
			t.Fatalf("line %v to %v: %+v %v", test.a, test.b, got, err)
		}
	}
	circle, err := CalculateMeasurement(m, "range", "circle", "owner", [][2]float64{{20, 20}, {20, 40}})
	if err != nil || circle.Feet != 10 || circle.Radius != 20 {
		t.Fatalf("range: %+v %v", circle, err)
	}
	for _, points := range [][][2]float64{{{0, 0}, {101, 1}}, {{0, 0}, {math.NaN(), 2}}, {{0, 0}, {100, 100}}} {
		if _, err := CalculateMeasurement(m, "line", "bad", "owner", points); err == nil {
			t.Fatalf("accepted invalid points %v", points)
		}
	}
}
