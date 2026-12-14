package room

import (
	"encoding/json"
	"fmt"
	"math"
	"strconv"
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
	if _, err := Apply(&s, DM, "dm", Message{Type: "asset.update", Payload: json.RawMessage(`{"id":"placement","size":3}`)}); err != nil {
		t.Fatal(err)
	}
	if p := s.Assets["placement"]; p.Size != 3 {
		t.Fatalf("updated size: %+v", p)
	}
	if _, err := Apply(&s, DM, "dm", Message{Type: "asset.update", Payload: json.RawMessage(`{"id":"placement","size":0}`)}); err == nil {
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

func TestGridSettingsAndSizing(t *testing.T) {
	var legacy struct {
		Map   Map            `json:"map"`
		Asset AssetPlacement `json:"asset"`
		Token Token          `json:"token"`
	}
	if err := json.Unmarshal([]byte(`{"map":{"url":"old","width":100,"height":100,"grid":10},"asset":{"id":"old","width":2,"height":3},"token":{"id":"old"}}`), &legacy); err != nil {
		t.Fatal(err)
	}
	if !legacy.Map.GridVisible || !legacy.Map.Snap || legacy.Asset.Size != 3 || legacy.Token.Size != 1 {
		t.Fatalf("legacy defaults: %+v", legacy)
	}
	s := Empty()
	apply := func(role Role, kind, data string) (Event, error) {
		return Apply(&s, role, "player", Message{Type: kind, Payload: json.RawMessage(data)})
	}
	if _, err := apply(DM, "map.set", `{"url":"map","width":100,"height":100,"grid":10}`); err != nil {
		t.Fatal(err)
	}
	if !s.Map.Snap || !s.Map.GridVisible {
		t.Fatalf("map defaults: %+v", s.Map)
	}
	s.Fog = []Fog{{ID: "f", Mode: "reveal", Shape: "rect", Points: [][]float64{{0, 0}, {20, 20}}}}
	s.Drawings = []Drawing{{ID: "d", Kind: "text", Color: "#f5f5f5", Text: "note"}}
	if _, err := apply(DM, "token.add", `{"id":"t","name":"Hero","x":15,"y":15,"ownerAccountId":"player","visionRadius":10}`); err != nil {
		t.Fatal(err)
	}
	if got := s.Tokens["t"]; got.Size != 1 || got.X != 15 {
		t.Fatalf("token default: %+v", got)
	}
	if _, err := apply(Player, "map.settings", `{"snap":false}`); err == nil {
		t.Fatal("player changed map settings")
	}
	if _, err := apply(DM, "map.settings", `{"snap":false,"gridVisible":false}`); err != nil {
		t.Fatal(err)
	}
	if len(s.Fog) != 1 || len(s.Drawings) != 1 {
		t.Fatal("settings cleared map content")
	}
	if _, err := apply(Player, "token.move", `{"id":"t","x":19,"y":19}`); err != nil {
		t.Fatal(err)
	}
	if got := s.Tokens["t"]; got.X != 19 || got.Y != 19 {
		t.Fatalf("snap off: %+v", got)
	}
	if _, err := apply(DM, "map.settings", `{"snap":true}`); err != nil {
		t.Fatal(err)
	}
	if s.Tokens["t"].X != 19 {
		t.Fatal("settings moved existing token")
	}
	if event, err := apply(Player, "token.move", `{"id":"t","x":19,"y":19}`); err != nil {
		t.Fatal(err)
	} else if s.Tokens["t"].X != 15 || !strings.Contains(string(event.Payload), `"x":15`) {
		t.Fatalf("player move did not broadcast snap: %+v", event)
	}
	if event, err := apply(DM, "token.update", `{"id":"t","size":2}`); err != nil {
		t.Fatal(err)
	} else if s.Tokens["t"].X != 20 || !strings.Contains(string(event.Payload), `"x":20`) {
		t.Fatalf("even resize: %+v", event)
	}
	if _, err := apply(DM, "token.update", `{"id":"t","size":3}`); err != nil || s.Tokens["t"].X != 25 {
		t.Fatalf("odd resize: %+v %v", s.Tokens["t"], err)
	}
	if _, err := apply(DM, "token.move", `{"id":"t","x":99,"y":99}`); err != nil || s.Tokens["t"].X != 85 {
		t.Fatalf("edge clamp: %+v %v", s.Tokens["t"], err)
	}
	for _, data := range []string{`{"id":"t","size":0}`, `{"id":"t","size":null}`, `{"id":"t","size":1.5}`, `{"id":"t","size":11}`} {
		if _, err := apply(DM, "token.update", data); err == nil {
			t.Fatalf("accepted invalid size %s", data)
		}
	}
	if _, err := apply(DM, "asset.add", `{"id":"a","asset_id":"image","kind":"prop","image":"/image","x":15,"y":15,"size":2}`); err != nil {
		t.Fatal(err)
	}
	if got := s.Assets["a"]; got.Size != 2 || got.X != 20 {
		t.Fatalf("prop size: %+v", got)
	}
	if _, err := apply(DM, "asset.update", `{"id":"a","size":null}`); err == nil {
		t.Fatal("null placement size accepted")
	}
	if _, err := apply(DM, "map.settings", `{"snap":false}`); err != nil {
		t.Fatal(err)
	}
	if _, err := apply(DM, "asset.update", `{"id":"a","x":18,"y":19}`); err != nil || s.Assets["a"].X != 18 {
		t.Fatalf("free placement move: %+v %v", s.Assets["a"], err)
	}
	if _, err := apply(DM, "map.settings", `{"snap":true}`); err != nil {
		t.Fatal(err)
	}
	if s.Assets["a"].X != 18 {
		t.Fatal("settings moved existing placement")
	}
	if _, err := apply(DM, "map.settings", `{"grid":40}`); err == nil {
		t.Fatal("grid increase made existing objects too large")
	}
	if _, err := apply(DM, "map.settings", `{"grid":20}`); err != nil {
		t.Fatal(err)
	}
	if s.Map.Grid != 20 {
		t.Fatal("grid size did not update")
	}
	if _, err := apply(DM, "map.settings", `{"gridVisible":true}`); err != nil {
		t.Fatal(err)
	}
	if !s.Map.GridVisible || !s.Map.Snap {
		t.Fatal("settings changed unexpectedly")
	}
	b, _ := json.Marshal(s)
	var loaded State
	if err := json.Unmarshal(b, &loaded); err != nil {
		t.Fatal(err)
	}
	if !loaded.Map.GridVisible || !loaded.Map.Snap || loaded.Tokens["t"].Size != 3 || loaded.Assets["a"].Size != 2 {
		t.Fatalf("snapshot recovery: %+v", loaded)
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
	for _, points := range [][][2]float64{{{0, 0}, {101, 1}}, {{0, 0}, {math.NaN(), 2}}} {
		if _, err := CalculateMeasurement(m, "line", "bad", "owner", points); err == nil {
			t.Fatalf("accepted invalid points %v", points)
		}
	}
}

func TestLineMeasurementWaypoints(t *testing.T) {
	m := Map{Width: 100, Height: 100, Grid: 10, FeetPerGrid: 5}
	got, err := CalculateMeasurement(m, "line", "id", "owner", [][2]float64{{5, 5}, {25, 5}, {25, 25}})
	if err != nil || got.Feet != 20 || len(got.Points) != 3 || got.Points[2] != [2]float64{25, 25} {
		t.Fatalf("3-point line = %+v %v", got, err)
	}
	nine := make([][2]float64, 9)
	if _, err := CalculateMeasurement(m, "line", "id", "owner", nine); err == nil {
		t.Fatal("accepted a 9-point line")
	}
	if _, err := CalculateMeasurement(m, "range", "id", "owner", [][2]float64{{5, 5}, {25, 5}, {25, 25}}); err == nil {
		t.Fatal("accepted a 3-point range")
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

func TestGridOffsetSnapMeasureAndSettings(t *testing.T) {
	s := Empty()
	apply := func(kind, data string) error {
		_, err := Apply(&s, DM, "dm", Message{Type: kind, Payload: json.RawMessage(data)})
		return err
	}
	if err := apply("map.set", `{"url":"m","width":200,"height":200,"grid":20,"gridOffsetX":5,"gridOffsetY":10}`); err != nil {
		t.Fatal(err)
	}
	for _, bad := range []string{`"gridOffsetX":20`, `"gridOffsetX":-1`, `"gridOffsetY":1e999`} {
		if err := apply("map.set", `{"url":"m","width":200,"height":200,"grid":20,`+bad+`}`); err == nil {
			t.Fatalf("accepted map offset %s", bad)
		}
	}
	x, y := place(s.Map, 52, 61, 1)
	if x != 55 || y != 60 {
		t.Fatalf("snap with offset = %v,%v want 55,60", x, y)
	}
	m, err := CalculateMeasurement(*s.Map, "line", "id", "owner", [][2]float64{{27, 32}, {67, 32}})
	if err != nil || m.Points[0] != [2]float64{35, 40} || m.Points[1] != [2]float64{75, 40} || m.Feet != 10 {
		t.Fatalf("measure with offset = %+v err=%v", m, err)
	}
	s.Fog = []Fog{{ID: "f", Mode: "hide", Shape: "rect"}}
	s.Walls = []Wall{{ID: "w", X1: 1, Y1: 1, X2: 2, Y2: 2}}
	if err := apply("map.settings", `{"gridOffsetX":8,"gridOffsetY":2}`); err != nil {
		t.Fatal(err)
	}
	if s.Map.GridOffsetX != 8 || s.Map.GridOffsetY != 2 || len(s.Fog) != 1 || len(s.Walls) != 1 {
		t.Fatalf("settings lost state: %+v", s)
	}
	if err := apply("map.settings", `{"gridOffsetX":20}`); err == nil {
		t.Fatal("accepted offset equal to grid")
	}
	if err := apply("map.settings", `{"grid":6}`); err != nil || s.Map.GridOffsetX != 2 || s.Map.GridOffsetY != 2 {
		t.Fatalf("shrinking grid must wrap offsets: %+v err=%v", s.Map, err)
	}
	var old Map
	if err := json.Unmarshal([]byte(`{"url":"o","width":10,"height":10,"grid":5}`), &old); err != nil || old.GridOffsetX != 0 || old.GridOffsetY != 0 {
		t.Fatalf("old map offset = %+v err=%v", old, err)
	}
}

func TestTokenAddFreeFindsNearestEmptyCell(t *testing.T) {
	var s State
	add := func(data string) (Event, error) {
		return Apply(&s, DM, "dm", Message{Type: "token.add", Payload: json.RawMessage(data)})
	}
	if _, err := Apply(&s, DM, "dm", Message{Type: "map.set", Payload: json.RawMessage(`{"url":"map","width":50,"height":50,"grid":10,"feetPerGrid":5}`)}); err != nil {
		t.Fatal(err)
	}
	want := [][2]float64{{15, 15}, {5, 15}, {15, 5}, {15, 25}, {25, 15}}
	for i, w := range want {
		if _, err := add(fmt.Sprintf(`{"id":"t%d","name":"Goblin","x":15,"y":15,"free":true}`, i)); err != nil {
			t.Fatal(err)
		}
		if got := s.Tokens[fmt.Sprintf("t%d", i)]; got.X != w[0] || got.Y != w[1] {
			t.Fatalf("token %d at %v,%v, want %v", i, got.X, got.Y, w)
		}
	}
	// A size-2 token needs a free 2x2 block.
	if _, err := add(`{"id":"big","name":"Ogre","x":15,"y":15,"size":2,"free":true}`); err != nil {
		t.Fatal(err)
	}
	for _, id := range []string{"t0", "t1", "t2", "t3", "t4"} {
		other, big := s.Tokens[id], s.Tokens["big"]
		if math.Abs(other.X-big.X) < 15 && math.Abs(other.Y-big.Y) < 15 {
			t.Fatalf("big token %+v overlaps %+v", big, other)
		}
	}
	// Without free, a token may stack on purpose (a drop on an occupied cell).
	if _, err := add(`{"id":"stack","name":"Goblin","x":15,"y":15}`); err != nil || s.Tokens["stack"].X != 15 {
		t.Fatalf("plain add moved: %+v %v", s.Tokens["stack"], err)
	}
	if _, err := add(`{"id":"bad","name":"Goblin","x":15,"y":15,"free":"yes"}`); err == nil {
		t.Fatal("accepted a non-boolean free")
	}
}

func TestTokenAddFreeKeepsPositionWhenMapIsFull(t *testing.T) {
	var s State
	_, _ = Apply(&s, DM, "dm", Message{Type: "map.set", Payload: json.RawMessage(`{"url":"map","width":10,"height":10,"grid":10,"feetPerGrid":5}`)})
	for i := range 2 {
		_, err := Apply(&s, DM, "dm", Message{Type: "token.add", Payload: json.RawMessage(fmt.Sprintf(`{"id":"t%d","name":"A","x":5,"y":5,"free":true}`, i))})
		if got := s.Tokens[fmt.Sprintf("t%d", i)]; err != nil || got.X != 5 || got.Y != 5 {
			t.Fatalf("token %d: %+v %v", i, got, err)
		}
	}
}

func TestDrawingOwnership(t *testing.T) {
	s := Empty()
	s.Drawings = []Drawing{{ID: "old", Kind: "text", Color: "#f5f5f5", Text: "from before owners"}}
	do := func(role Role, account, typ, p string) error {
		_, err := Apply(&s, role, account, Message{Type: typ, Payload: json.RawMessage(p)})
		return err
	}
	if err := do(DM, "dm", "drawing.add", `{"id":"d","kind":"text","color":"#f5f5f5","x":1,"y":1,"text":"dm"}`); err != nil {
		t.Fatal(err)
	}
	// a client cannot claim another owner
	if err := do(Player, "p1", "drawing.add", `{"id":"p","kind":"text","color":"#f5f5f5","x":1,"y":1,"text":"p1","owner":"dm"}`); err != nil {
		t.Fatal(err)
	}
	if got := s.Drawings[2].Owner; got != "p1" {
		t.Fatalf("owner=%q, want the sender", got)
	}
	for _, c := range []struct{ account, id string }{{"p1", "d"}, {"p1", "old"}, {"p2", "p"}} {
		if do(Player, c.account, "drawing.remove", `{"id":"`+c.id+`"}`) == nil {
			t.Fatalf("player %s removed drawing %s", c.account, c.id)
		}
	}
	if err := do(Player, "p1", "drawing.remove", `{"id":"p"}`); err != nil {
		t.Fatalf("player could not remove own drawing: %v", err)
	}
	for _, id := range []string{"old", "d"} {
		if err := do(DM, "dm", "drawing.remove", `{"id":"`+id+`"}`); err != nil {
			t.Fatalf("DM could not remove %s: %v", id, err)
		}
	}
}

func TestPlayerViewHasNoWallsAndNoDarkPlacements(t *testing.T) {
	s := Empty()
	s.Map = &Map{URL: "map", Width: 200, Height: 60, Grid: 10}
	s.Tokens["seer"] = Token{ID: "seer", Name: "Seer", X: 10, Y: 10, OwnerAccountID: "owner", VisionRadius: 2}
	s.Walls = []Wall{{ID: "wall", X1: 100, Y1: 0, X2: 100, Y2: 50}}
	s.Fog = []Fog{{ID: "hide", Mode: "hide", Shape: "rect", Points: [][]float64{{150, 0}, {200, 60}}}, {ID: "reveal", Mode: "reveal", Shape: "rect", Points: [][]float64{{100, 0}, {140, 20}}}}
	s.Assets["near"] = AssetPlacement{ID: "near", AssetID: "a", Kind: "prop", Image: "/a", X: 15, Y: 15, Size: 1}
	s.Assets["far"] = AssetPlacement{ID: "far", AssetID: "a", Kind: "prop", Image: "/a", X: 155, Y: 15, Size: 1}
	// A large placement shows when one cell of its footprint is lit.
	s.Assets["wide"] = AssetPlacement{ID: "wide", AssetID: "a", Kind: "effect", Image: "/a", X: 60, Y: 30, Size: 6}
	player := s.ForAccount(Player, "owner")
	if len(player.Walls) != 0 {
		t.Fatalf("player got walls: %+v", player.Walls)
	}
	if len(player.Fog) != 0 {
		t.Fatalf("player got fog shapes: %+v", player.Fog)
	}
	if _, ok := player.Assets["near"]; !ok {
		t.Fatal("lit placement missing")
	}
	if _, ok := player.Assets["wide"]; !ok {
		t.Fatal("partly lit placement missing")
	}
	if _, ok := player.Assets["far"]; ok {
		t.Fatal("dark placement sent to player")
	}
	if other := s.ForAccount(Player, "other"); len(other.Assets) != 0 {
		t.Fatalf("player with no vision got placements: %+v", other.Assets)
	}
	dm := s.ForAccount(DM, "dm")
	if len(dm.Walls) != 1 || len(dm.Assets) != 3 || len(s.Assets) != 3 || len(s.Walls) != 1 || len(dm.Fog) != 2 || len(s.Fog) != 2 {
		t.Fatal("DM view or stored state changed")
	}
	s.Map = nil
	if got := s.ForAccount(Player, "other"); len(got.Assets) != 3 {
		t.Fatal("no map: player should get all placements")
	}
}

func TestCollectionCaps(t *testing.T) {
	s := Empty()
	for i := 0; i < maxTokens; i++ {
		s.Tokens[strconv.Itoa(i)] = Token{}
	}
	for i := 0; i < maxPlacements; i++ {
		s.Assets[strconv.Itoa(i)] = AssetPlacement{}
	}
	s.Fog = make([]Fog, maxFog)
	s.Walls = make([]Wall, maxWalls)
	s.Drawings = make([]Drawing, maxDrawings)
	s.Combat.Entries = make([]Entry, maxCombatEntries)
	for typ, c := range map[string][2]string{
		"token.add":   {`{"id":"new","name":"n"}`, "too many tokens"},
		"asset.add":   {`{"id":"new","asset_id":"asset","kind":"effect","image":"/image","x":70,"y":70}`, "too many placements"},
		"fog.add":     {`{"id":"new","mode":"reveal","shape":"rect","points":[[0,0],[1,1]]}`, "too many fog shapes"},
		"wall.add":    {`{"id":"new","x1":0,"y1":0,"x2":1,"y2":1}`, "too many walls"},
		"drawing.add": {`{"id":"new","kind":"text","color":"#f5f5f5","x":1,"y":2,"text":"hi"}`, "too many drawings"},
		"combat.add":  {`{"id":"new","name":"n","init":1}`, "too many combat entries"},
	} {
		if _, err := Apply(&s, DM, "dm", Message{Type: typ, Payload: json.RawMessage(c[0])}); err == nil || err.Error() != c[1] {
			t.Errorf("%s at the cap: got %v, want %q", typ, err, c[1])
		}
	}
	// One under each cap, the same adds pass.
	delete(s.Tokens, "0")
	delete(s.Assets, "0")
	s.Fog, s.Walls, s.Drawings, s.Combat.Entries = s.Fog[1:], s.Walls[1:], s.Drawings[1:], s.Combat.Entries[1:]
	for typ, p := range map[string]string{
		"token.add": `{"id":"new","name":"n"}`,
		"wall.add":  `{"id":"new","x1":0,"y1":0,"x2":1,"y2":1}`,
	} {
		if _, err := Apply(&s, DM, "dm", Message{Type: typ, Payload: json.RawMessage(p)}); err != nil {
			t.Errorf("%s under the cap: %v", typ, err)
		}
	}
}

func TestMeasurementClampsPartialEdgeCells(t *testing.T) {
	m := Map{Width: 1400, Height: 900, Grid: 70, GridOffsetX: 35, GridOffsetY: 35, FeetPerGrid: 5}
	got, err := CalculateMeasurement(m, "line", "id", "owner", [][2]float64{{10, 10}, {1390, 890}})
	if err != nil {
		t.Fatal(err)
	}
	// First full cell centre is 70,70. Last full cell is index 18 across, 11 down: 1365,840.
	if got.Points[0] != [2]float64{70, 70} || got.Points[1] != [2]float64{1330, 840} {
		t.Fatalf("clamped points = %v", got.Points)
	}
}

func TestMapSettingsRejectsGridThatDoesNotFitTokens(t *testing.T) {
	var s State
	for _, msg := range []Message{
		{Type: "map.set", Payload: json.RawMessage(`{"url":"m","width":1400,"height":900,"grid":70,"feetPerGrid":5}`)},
		{Type: "token.add", Payload: json.RawMessage(`{"id":"big","name":"Ogre","x":140,"y":140,"size":2}`)},
	} {
		if _, err := Apply(&s, DM, "dm", msg); err != nil {
			t.Fatal(err)
		}
	}
	_, err := Apply(&s, DM, "dm", Message{Type: "map.settings", Payload: json.RawMessage(`{"grid":500}`)})
	if err == nil || err.Error() != "grid size does not fit tokens" || s.Map.Grid != 70 {
		t.Fatalf("err=%v grid=%v", err, s.Map.Grid)
	}
}

func TestFreeMoveIsDMOnly(t *testing.T) {
	s := Empty()
	apply := func(role Role, kind, data string) error {
		_, err := Apply(&s, role, string(role), Message{Type: kind, Payload: json.RawMessage(data)})
		return err
	}
	if err := apply(DM, "map.set", `{"url":"m","width":700,"height":700,"grid":70}`); err != nil {
		t.Fatal(err)
	}
	s.Tokens["t"] = Token{ID: "t", Name: "T", X: 35, Y: 35, Size: 1, OwnerAccountID: string(Player)}
	if err := apply(DM, "token.move", `{"id":"t","x":101,"y":122,"free":true}`); err != nil || s.Tokens["t"].X != 101 || s.Tokens["t"].Y != 122 {
		t.Fatalf("DM free move = %+v err=%v", s.Tokens["t"], err)
	}
	if err := apply(DM, "token.move", `{"id":"t","x":5,"y":122,"free":true}`); err != nil || s.Tokens["t"].X != 35 {
		t.Fatalf("free move must clamp to the map: %+v err=%v", s.Tokens["t"], err)
	}
	if err := apply(Player, "token.move", `{"id":"t","x":101,"y":122,"free":true}`); err == nil || err.Error() != "only the DM may place off grid" {
		t.Fatalf("player free move err=%v", err)
	}
	if err := apply(Player, "tokens.move", `{"moves":[{"id":"t","x":101,"y":122}],"free":true}`); err == nil {
		t.Fatal("player free group move accepted")
	}
	s.Assets["a"] = AssetPlacement{ID: "a", AssetID: "x", Kind: "prop", Image: "/i", X: 35, Y: 35, Size: 1}
	if err := apply(DM, "asset.update", `{"id":"a","x":101,"y":122,"free":true}`); err != nil || s.Assets["a"].X != 101 || s.Assets["a"].Y != 122 {
		t.Fatalf("DM free asset move = %+v err=%v", s.Assets["a"], err)
	}
	if err := apply(DM, "asset.update", `{"id":"a","x":101,"y":122}`); err != nil || s.Assets["a"].X != 105 {
		t.Fatalf("snapped asset move = %+v err=%v", s.Assets["a"], err)
	}
	if err := apply(DM, "asset.update", `{"id":"a","size":11}`); err == nil {
		t.Fatal("oversized asset accepted")
	}
}

func TestDrawingShapesMoveClear(t *testing.T) {
	s := Empty()
	s.Map = &Map{URL: "map", Width: 100, Height: 100, Grid: 10}
	do := func(role Role, account, typ, p string) error {
		_, err := Apply(&s, role, account, Message{Type: typ, Payload: json.RawMessage(p)})
		return err
	}
	for _, kind := range []string{"line", "rect", "circle"} {
		if err := do(Player, "p1", "drawing.add", `{"id":"`+kind+`","kind":"`+kind+`","color":"#e5484d","width":2,"points":[[10,10],[20,30]]}`); err != nil {
			t.Fatalf("%s: %v", kind, err)
		}
		if do(Player, "p1", "drawing.add", `{"id":"x","kind":"`+kind+`","color":"#e5484d","width":2,"points":[[1,1],[2,2],[3,3]]}`) == nil {
			t.Fatalf("%s with 3 points accepted", kind)
		}
	}
	if err := do(DM, "dm", "drawing.add", `{"id":"d","kind":"text","color":"#f5f5f5","x":5,"y":5,"text":"dm"}`); err != nil {
		t.Fatal(err)
	}
	if err := do(Player, "p1", "drawing.move", `{"id":"rect","dx":5,"dy":-5}`); err != nil {
		t.Fatal(err)
	}
	if got := s.Drawings[1].Points; got[0][0] != 15 || got[1][1] != 25 {
		t.Fatalf("moved points %v", got)
	}
	if do(Player, "p1", "drawing.move", `{"id":"rect","dx":90,"dy":0}`) == nil {
		t.Fatal("move off the map accepted")
	}
	if do(Player, "p1", "drawing.move", `{"id":"d","dx":1,"dy":1}`) == nil || do(Player, "p2", "drawing.move", `{"id":"line","dx":1,"dy":1}`) == nil {
		t.Fatal("player moved another user's drawing")
	}
	if err := do(DM, "dm", "drawing.move", `{"id":"d","dx":1,"dy":2}`); err != nil || s.Drawings[3].X != 6 || s.Drawings[3].Y != 7 {
		t.Fatalf("DM move of note: %v %+v", err, s.Drawings[3])
	}
	if do(Player, "p1", "drawing.clear", `{"mine":false}`) == nil {
		t.Fatal("player cleared all drawings")
	}
	if err := do(Player, "p2", "drawing.clear", `{"mine":true}`); err != nil || len(s.Drawings) != 4 {
		t.Fatalf("p2 clear removed other drawings: %v %d", err, len(s.Drawings))
	}
	if err := do(Player, "p1", "drawing.clear", `{"mine":true}`); err != nil || len(s.Drawings) != 1 || s.Drawings[0].ID != "d" {
		t.Fatalf("p1 clear: %v %+v", err, s.Drawings)
	}
	if err := do(DM, "dm", "drawing.clear", `{"mine":false}`); err != nil || len(s.Drawings) != 0 {
		t.Fatalf("DM clear all: %v %+v", err, s.Drawings)
	}
}

func TestOwnedTokenFootprintVisibility(t *testing.T) {
	for _, tc := range []struct {
		name                   string
		size                   int
		x, y                   float64
		minX, maxX, minY, maxY int
	}{
		{"size 1", 1, 105, 105, 3, 6, 3, 6},
		{"size 2", 2, 105, 105, 1, 8, 1, 8},
		{"legacy size 0", 0, 105, 105, 3, 6, 3, 6},
		{"lower boundary", 1, 5, 5, 0, 1, 0, 1},
		{"upper boundary", 1, 695, 695, 33, 34, 33, 34},
		{"unsnapped", 1, 112, 137, 3, 7, 5, 8},
	} {
		t.Run(tc.name, func(t *testing.T) {
			s := Empty()
			s.Map = &Map{URL: "map", Width: 700, Height: 700, Grid: 70}
			token := Token{ID: "hero", Name: "Hero", X: tc.x, Y: tc.y, Size: tc.size, OwnerAccountID: "owner"}
			s.Tokens[token.ID] = token
			s.Tokens["unowned"] = Token{ID: "unowned", X: 500, Y: 500, Size: 1}
			visible, explored := s.visibleCells("owner")
			want := (tc.maxX - tc.minX + 1) * (tc.maxY - tc.minY + 1)
			if len(visible) != want || len(explored) != want {
				t.Fatalf("footprint cell counts: visible=%d explored=%d want=%d", len(visible), len(explored), want)
			}
			for y := tc.minY; y <= tc.maxY; y++ {
				for x := tc.minX; x <= tc.maxX; x++ {
					key := cellKey(x, y)
					if !visible[key] || !explored[key] {
						t.Fatalf("missing footprint cell %s for size %d", key, max(tc.size, 1))
					}
				}
			}
			center := cellKey(int(math.Floor(tc.x/visionCell)), int(math.Floor(tc.y/visionCell)))
			if !visible[center] || !s.canSee(Player, "owner")(token) || s.ForAccount(Player, "owner").Tokens[token.ID].ID != token.ID {
				t.Fatal("owner cannot see the token center")
			}
			if len(s.Explored) != 0 {
				t.Fatal("visibility calculation mutated saved exploration")
			}
			for _, account := range []string{"other", ""} {
				v, e := s.visibleCells(account)
				view := s.ForAccount(Player, account)
				if len(v) != 0 || len(e) != 0 || len(view.Visibility) != 0 || len(view.Exploration) != 0 || len(view.Tokens) != 0 || s.canSee(Player, account)(token) {
					t.Fatalf("owner fallback leaked to account %q", account)
				}
			}
			if _, err := apply(&s, DM, "dm", "fog.add", `{"id":"hide","mode":"hide","shape":"rect","points":[[0,0],[700,700]]}`); err != nil {
				t.Fatal(err)
			}
			visible, explored = s.visibleCells("owner")
			if len(visible) != want || len(explored) != want || !s.canSee(Player, "owner")(token) || s.ForAccount(Player, "owner").Tokens[token.ID].ID != token.ID {
				t.Fatal("manual fog covered the owner footprint")
			}
			token.Hidden = true
			s.Tokens[token.ID] = token
			visible, explored = s.visibleCells("owner")
			if len(visible) != 0 || len(explored) != 0 {
				t.Fatal("hidden token added footprint cells")
			}
			for _, account := range []string{"owner", "other", ""} {
				if s.canSee(Player, account)(token) || len(s.ForAccount(Player, account).Tokens) != 0 {
					t.Fatalf("hidden token exposed to account %q", account)
				}
			}
			if _, err := apply(&s, Player, "owner", "token.update", `{"id":"hero","lightRadius":4}`); err == nil || err.Error() != "token not found" {
				t.Fatalf("owner changed hidden token light: %v", err)
			}
			if !s.canSee(DM, "dm")(token) || s.ForAccount(DM, "dm").Tokens[token.ID].ID != token.ID {
				t.Fatal("DM lost the hidden token")
			}
		})
	}
}

// An owner may set the token size, so a resize must not uncover the fogged map.
func TestOwnerResizeDoesNotUncoverMap(t *testing.T) {
	s := tokenState()
	s.Tokens["far"] = Token{ID: "far", Name: "Far", X: 665, Y: 665, Size: 1}
	if _, err := apply(&s, DM, "dm", "fog.add", `{"id":"hide","mode":"hide","shape":"rect","points":[[0,0],[700,700]]}`); err != nil {
		t.Fatal(err)
	}
	if _, err := apply(&s, Player, "p1", "token.update", `{"id":"mine","size":10}`); err != nil {
		t.Fatal(err)
	}
	view := s.ForAccount(Player, "p1")
	if _, ok := view.Tokens["mine"]; !ok {
		t.Fatal("owner lost the resized token")
	}
	if _, ok := view.Tokens["far"]; ok {
		t.Fatal("resize exposed a fogged token")
	}
	// Four 70-pixel squares centered at 350 span cells 10 to 24 on each axis.
	if len(view.Visibility) != 15*15 {
		t.Fatalf("resize revealed %d cells, want %d", len(view.Visibility), 15*15)
	}
}
