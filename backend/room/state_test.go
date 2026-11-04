package room

import (
	"encoding/json"
	"fmt"
	"math"
	"strings"
	"testing"
)

func TestTokenPropertiesValidationAndLegacyDefaults(t *testing.T) {
	s := Empty()
	if err := json.Unmarshal([]byte(`{"tokens":{"old":{"id":"old","name":"Old","x":1,"y":2}},"fog":[],"combat":{"entries":[]}}`), &s); err != nil {
		t.Fatal(err)
	}
	old := s.Tokens["old"]
	if old.CurrentHP != 0 || old.MaxHP != 0 || old.LightRadius != 0 || old.VisionRadius != 0 || len(old.Auras) != 0 {
		t.Fatalf("legacy token defaults changed: %+v", old)
	}
	if _, err := Apply(&s, DM, "dm", Message{Type: "token.update", Payload: json.RawMessage(`{"id":"old","ownerAccountId":"player","currentHp":4,"maxHp":8,"lightRadius":2,"visionRadius":6,"auras":[{"radius":3,"color":"#ffcc66"}]}`)}); err != nil {
		t.Fatal(err)
	}
	updated := s.Tokens["old"]
	if updated.OwnerAccountID != "player" || updated.CurrentHP != 4 || updated.MaxHP != 8 || updated.LightRadius != 2 || updated.VisionRadius != 6 || len(updated.Auras) != 1 {
		t.Fatalf("properties not stored: %+v", updated)
	}
	for _, payload := range []string{`{"id":"old","currentHp":9}`, `{"id":"old","maxHp":-1}`, `{"id":"old","lightRadius":-1}`, `{"id":"old","visionRadius":1e999}`, `{"id":"old","auras":[{"radius":-1,"color":"#ffffff"}]}`} {
		if _, err := Apply(&s, DM, "dm", Message{Type: "token.update", Payload: json.RawMessage(payload)}); err == nil {
			t.Fatalf("accepted invalid update %s", payload)
		}
	}
}

func TestVisionWallsSharedLightFogPrecedenceAndExplorationRestore(t *testing.T) {
	s := Empty()
	s.Map = &Map{URL: "map", Width: 100, Height: 60, Grid: 10}
	s.Tokens["seer"] = Token{ID: "seer", Name: "Seer", X: 10, Y: 10, OwnerAccountID: "owner", VisionRadius: 5, LightRadius: 5}
	s.Walls = []Wall{{ID: "wall", X1: 30, Y1: 0, X2: 30, Y2: 50}}
	s.Tokens["seer"] = Token{ID: "seer", Name: "Seer", X: 10, Y: 10, OwnerAccountID: "owner", VisionRadius: 5}
	visible, _ := s.visibleCells("owner")
	if !visible[cellKey(0, 1)] {
		t.Fatal("owned token did not provide vision")
	}
	visible, _ = s.visibleCells("other")
	if len(visible) != 0 {
		t.Fatal("vision leaked to another account")
	}
	s.Tokens["seer"] = Token{ID: "seer", Name: "Seer", X: 10, Y: 10, OwnerAccountID: "owner", VisionRadius: 5, LightRadius: 5}
	visible, _ = s.visibleCells("other")
	if visible[cellKey(2, 0)] {
		t.Fatal("wall did not block shared light")
	}
	if !visible[cellKey(0, 0)] {
		t.Fatal("shared light did not reveal area to other players")
	}
	if _, err := Apply(&s, DM, "dm", Message{Type: "fog.add", Payload: json.RawMessage(`{"id":"reveal","mode":"reveal","shape":"rect","points":[[40,0],[60,30]]}`)}); err != nil {
		t.Fatal(err)
	}
	visible, _ = s.visibleCells("other")
	if !visible[cellKey(2, 0)] {
		t.Fatal("manual reveal did not bypass wall")
	}
	s.Explored["other"] = map[string]bool{cellKey(2, 0): true}
	if _, err := Apply(&s, DM, "dm", Message{Type: "fog.add", Payload: json.RawMessage(`{"id":"hide","mode":"hide","shape":"rect","points":[[40,0],[60,30]]}`)}); err != nil {
		t.Fatal(err)
	}
	visible, _ = s.visibleCells("other")
	if visible[cellKey(2, 0)] {
		t.Fatal("hide shape did not take precedence")
	}
	if !s.Explored["other"][cellKey(2, 0)] {
		t.Fatal("hide shape erased saved exploration")
	}
	playerView := s.ForAccount(Player, "other")
	for _, cell := range playerView.Exploration {
		if cellKey(cell.X, cell.Y) == cellKey(2, 0) {
			t.Fatal("hide shape did not mask explored area")
		}
	}
	if _, err := Apply(&s, DM, "dm", Message{Type: "fog.remove", Payload: json.RawMessage(`{"id":"hide"}`)}); err != nil {
		t.Fatal(err)
	}
	playerView = s.ForAccount(Player, "other")
	foundExplored := false
	for _, cell := range playerView.Exploration {
		if cellKey(cell.X, cell.Y) == cellKey(2, 0) {
			foundExplored = true
		}
	}
	if !foundExplored {
		t.Fatal("removing hide shape did not restore exploration")
	}
	s.Explored["other"] = map[string]bool{cellKey(4, 2): true}
	b, err := json.Marshal(s)
	if err != nil {
		t.Fatal(err)
	}
	var restored State
	if err = json.Unmarshal(b, &restored); err != nil {
		t.Fatal(err)
	}
	player := restored.ForAccount(Player, "other")
	if len(player.Exploration) == 0 || player.Explored != nil {
		t.Fatalf("exploration did not restore safely: %+v", player)
	}
}

func TestWallMessagesAreDMOnlyAndMapChangesClearWalls(t *testing.T) {
	s := Empty()
	s.Explored["p"] = map[string]bool{cellKey(1, 1): true}
	if _, err := Apply(&s, Player, "p", Message{Type: "wall.add", Payload: json.RawMessage(`{"id":"w","x1":0,"y1":0,"x2":1,"y2":1}`)}); err == nil {
		t.Fatal("player added a wall")
	}
	if _, err := Apply(&s, DM, "dm", Message{Type: "wall.add", Payload: json.RawMessage(`{"id":"w","x1":0,"y1":0,"x2":10,"y2":10}`)}); err != nil {
		t.Fatal(err)
	}
	if _, err := Apply(&s, DM, "dm", Message{Type: "map.set", Payload: json.RawMessage(`{"url":"next","width":100,"height":100,"grid":10}`)}); err != nil {
		t.Fatal(err)
	}
	if len(s.Walls) != 0 || len(s.Explored) != 0 {
		t.Fatalf("map change kept old geometry: %+v %+v", s.Walls, s.Explored)
	}
}

func BenchmarkVisibleCellsCrowdedMap(b *testing.B) {
	s := Empty()
	s.Map = &Map{URL: "map", Width: 2500, Height: 1800, Grid: 70}
	for i := 0; i < 30; i++ {
		x, y := float64((i%6)*400+60), float64((i/6)*300+60)
		s.Tokens[fmt.Sprintf("token-%d", i)] = Token{ID: fmt.Sprintf("token-%d", i), Name: "Guard", X: x, Y: y, OwnerAccountID: "player", VisionRadius: 7, LightRadius: 4}
	}
	for i := 0; i < 40; i++ {
		x, y := float64((i%8)*300), float64((i/8)*350)
		s.Walls = append(s.Walls, Wall{ID: fmt.Sprintf("wall-%d", i), X1: x, Y1: y, X2: x + 120, Y2: y + 40})
	}
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		s.visibleCells("player")
	}
}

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

func TestMapFeetPerGridDefaultAndValidation(t *testing.T) {
	var legacy Map
	if err := json.Unmarshal([]byte(`{"url":"map","width":100,"height":100,"grid":10,"asset_id":"a"}`), &legacy); err != nil || legacy.FeetPerGrid != 5 || legacy.AssetID != "a" {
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
	if err := do(DM, "map.set", `{"url":"u","width":1,"height":1,"grid":10}`); err != nil || len(s.Drawings) != 0 {
		t.Fatalf("map.set did not clear: %v %v", err, s.Drawings)
	}
}
