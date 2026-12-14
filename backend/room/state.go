package room

import (
	"encoding/json"
	"errors"
	"fmt"
	"math"
	"slices"
	"strconv"
	"strings"
	"unicode/utf8"
)

type Role string

const (
	DM     Role = "dm"
	Player Role = "player"
)

type Map struct {
	URL         string  `json:"url"`
	AssetID     string  `json:"asset_id,omitempty"`
	Width       float64 `json:"width"`
	Height      float64 `json:"height"`
	Grid        float64 `json:"grid"`
	GridOffsetX float64 `json:"gridOffsetX"`
	GridOffsetY float64 `json:"gridOffsetY"`
	FeetPerGrid float64 `json:"feetPerGrid"`
	GridVisible bool    `json:"gridVisible"`
	Snap        bool    `json:"snap"`
}

// UnmarshalJSON defaults feetPerGrid to 5 for maps saved before the field existed.
func (m *Map) UnmarshalJSON(data []byte) error {
	type plain Map
	v := plain{FeetPerGrid: 5, GridVisible: true, Snap: true}
	if err := json.Unmarshal(data, &v); err != nil {
		return err
	}
	*m = Map(v)
	return nil
}

type Token struct {
	ID             string  `json:"id"`
	Name           string  `json:"name"`
	X              float64 `json:"x"`
	Y              float64 `json:"y"`
	Size           int     `json:"size"`
	Hidden         bool    `json:"hidden"`
	Image          string  `json:"image,omitempty"`
	AssetID        string  `json:"asset_id,omitempty"`
	OwnerAccountID string  `json:"ownerAccountId,omitempty"`
	CurrentHP      int     `json:"currentHp"`
	MaxHP          int     `json:"maxHp"`
	LightRadius    float64 `json:"lightRadius"`
	VisionRadius   float64 `json:"visionRadius"`
	Auras          []Aura  `json:"auras"`
	Locked         bool    `json:"locked"`
	// Conditions are 5e SRD condition names. Combat entries keep their own timed conditions.
	Conditions []string `json:"conditions"`
}

func (t *Token) UnmarshalJSON(data []byte) error {
	type tokenJSON Token
	value := tokenJSON{Auras: []Aura{}, Size: 1}
	if err := json.Unmarshal(data, &value); err != nil {
		return err
	}
	if value.Auras == nil {
		value.Auras = []Aura{}
	}
	if value.Conditions == nil {
		value.Conditions = []string{}
	}
	*t = Token(value)
	return nil
}

type Aura struct {
	Radius float64 `json:"radius"`
	Color  string  `json:"color"`
}
type Wall struct {
	ID string  `json:"id"`
	X1 float64 `json:"x1"`
	Y1 float64 `json:"y1"`
	X2 float64 `json:"x2"`
	Y2 float64 `json:"y2"`
}
type Cell struct {
	X int `json:"x"`
	Y int `json:"y"`
}
type Fog struct {
	ID     string      `json:"id"`
	Mode   string      `json:"mode"`
	Shape  string      `json:"shape"`
	Points [][]float64 `json:"points"`
}
type AssetPlacement struct {
	ID      string  `json:"id"`
	AssetID string  `json:"asset_id"`
	Kind    string  `json:"kind"`
	Image   string  `json:"image"`
	X       float64 `json:"x"`
	Y       float64 `json:"y"`
	Size    int     `json:"size"`
}

func (p *AssetPlacement) UnmarshalJSON(data []byte) error {
	type plain AssetPlacement
	v := struct {
		plain
		Width  float64 `json:"width"`
		Height float64 `json:"height"`
	}{plain: plain{Size: 1}}
	if err := json.Unmarshal(data, &v); err != nil {
		return err
	}
	var fields map[string]json.RawMessage
	if err := json.Unmarshal(data, &fields); err != nil {
		return err
	}
	if _, hasSize := fields["size"]; !hasSize {
		v.Size = int(math.Ceil(math.Max(v.Width, v.Height)))
		if v.Size < 1 {
			v.Size = 1
		}
	}
	*p = AssetPlacement(v.plain)
	return nil
}

type Drawing struct {
	ID     string      `json:"id"`
	Kind   string      `json:"kind"`
	Color  string      `json:"color"`
	Width  float64     `json:"width,omitempty"`
	Points [][]float64 `json:"points,omitempty"`
	X      float64     `json:"x,omitempty"`
	Y      float64     `json:"y,omitempty"`
	Text   string      `json:"text,omitempty"`
	Owner  string      `json:"owner,omitempty"` // account that drew it; empty on drawings from before task 464
}

const (
	maxDrawings     = 200
	maxTokens       = 500
	maxPlacements   = 500
	maxFog          = 500
	maxWalls        = 2000
	maxStrokePoints = 500
	maxNoteRunes    = 200
)

// conditions5e are the 15 SRD conditions a token can carry.
var conditions5e = map[string]bool{"blinded": true, "charmed": true, "deafened": true, "exhaustion": true, "frightened": true, "grappled": true, "incapacitated": true, "invisible": true, "paralyzed": true, "petrified": true, "poisoned": true, "prone": true, "restrained": true, "stunned": true, "unconscious": true}

func validConditions(list []string) bool {
	seen := map[string]bool{}
	for _, c := range list {
		if !conditions5e[c] || seen[c] {
			return false
		}
		seen[c] = true
	}
	return true
}

// maxBatch caps the tokens in one tokens.* message.
const maxBatch = 200

var drawColors = map[string]bool{"#f5f5f5": true, "#e5484d": true, "#f5a524": true, "#30a46c": true, "#3e63dd": true, "#8e4ec6": true}
var drawWidths = map[float64]bool{2: true, 4: true, 8: true}

func validDrawing(d Drawing) bool {
	if d.ID == "" || len(d.ID) > 64 || !drawColors[d.Color] {
		return false
	}
	switch d.Kind {
	case "stroke", "line", "rect", "circle":
		// A shape has exactly 2 points: the ends of a line, opposite rect corners, or circle centre and edge.
		if !drawWidths[d.Width] || len(d.Points) < 2 || len(d.Points) > maxStrokePoints || d.Text != "" || (d.Kind != "stroke" && len(d.Points) != 2) {
			return false
		}
		for _, p := range d.Points {
			if len(p) != 2 || !finite(p[0]) || !finite(p[1]) {
				return false
			}
		}
		return true
	case "text":
		n := utf8.RuneCountInString(strings.TrimSpace(d.Text))
		return n > 0 && utf8.RuneCountInString(d.Text) <= maxNoteRunes && finite(d.X) && finite(d.Y) && d.Points == nil && d.Width == 0
	}
	return false
}

type State struct {
	Rev         int64                      `json:"rev"`
	Map         *Map                       `json:"map"`
	Tokens      map[string]Token           `json:"tokens"`
	Fog         []Fog                      `json:"fog"`
	Drawings    []Drawing                  `json:"drawings"`
	Combat      Combat                     `json:"combat"`
	Walls       []Wall                     `json:"walls"`
	Explored    map[string]map[string]bool `json:"explored"`
	Visibility  []Cell                     `json:"visibility,omitempty"`
	Exploration []Cell                     `json:"exploration,omitempty"`
	Assets      map[string]AssetPlacement  `json:"assets"`
}
type Message struct {
	Type    string          `json:"type"`
	Payload json.RawMessage `json:"payload"`
	// Walls are the walls of a map asset. The server sets them for map.set. Clients cannot.
	Walls []Wall `json:"-"`
}
type Event struct {
	Rev     int64           `json:"rev"`
	Type    string          `json:"type"`
	Payload json.RawMessage `json:"payload"`
}

func Empty() State {
	return State{Tokens: map[string]Token{}, Fog: []Fog{}, Drawings: []Drawing{}, Walls: []Wall{}, Explored: map[string]map[string]bool{}, Assets: map[string]AssetPlacement{}, Combat: Combat{Entries: []Entry{}}}
}
func (s State) For(role Role) State {
	if role == DM {
		return s
	}
	out := s
	out.Combat = s.Combat.For(role)
	out.Tokens = make(map[string]Token, len(s.Tokens))
	for id, token := range s.Tokens {
		if !token.Hidden {
			out.Tokens[id] = token
		}
	}
	return out
}

func (s State) ForAccount(role Role, account string) State {
	out := s.For(role)
	if role != Player {
		return out
	}
	out.Explored = nil
	visible, explored := s.visibleCells(account)
	out.Visibility = cells(visible)
	out.Exploration = cells(s.exploredForView(explored))
	for id, token := range out.Tokens {
		if s.Map != nil && !visible[cellKey(int(math.Floor(token.X/visionCell)), int(math.Floor(token.Y/visionCell)))] {
			delete(out.Tokens, id)
		}
	}
	// Players get no wall or fog geometry and only the placements they can see now.
	out.Walls = []Wall{}
	// Players get no fog shapes. Visibility cells already hold reveal and hide.
	out.Fog = []Fog{}
	if s.Map != nil {
		grid := s.Map.Grid
		if grid <= 0 {
			grid = 70
		}
		out.Assets = map[string]AssetPlacement{}
		for id, a := range s.Assets {
			half := float64(a.Size) * grid / 2
			if anyCell(visible, a.X-half, a.Y-half, a.X+half, a.Y+half) {
				out.Assets[id] = a
			}
		}
	}
	return out
}

// anyCell reports whether the set has a vision cell that overlaps the rectangle.
func anyCell(set map[string]bool, x1, y1, x2, y2 float64) bool {
	for y := int(math.Floor(y1 / visionCell)); float64(y)*visionCell < y2; y++ {
		for x := int(math.Floor(x1 / visionCell)); float64(x)*visionCell < x2; x++ {
			if set[cellKey(x, y)] {
				return true
			}
		}
	}
	return false
}

const visionCell = 20.0

// maxOwnerFootprint caps the squares an owned token reveals to its owner (Gargantuan).
// Owners set their own token size, so without a cap a resize would uncover the map.
const maxOwnerFootprint = 4

func cellKey(x, y int) string { return fmt.Sprintf("%d:%d", x, y) }
func cells(set map[string]bool) []Cell {
	out := make([]Cell, 0, len(set))
	for key := range set {
		var x, y int
		fmt.Sscanf(key, "%d:%d", &x, &y)
		out = append(out, Cell{X: x, Y: y})
	}
	return out
}
func (s State) visibleCells(account string) (map[string]bool, map[string]bool) {
	visible := map[string]bool{}
	explored := map[string]bool{}
	if s.Map == nil {
		return visible, explored
	}
	step := visionCell
	grid := s.Map.Grid
	if grid <= 0 {
		grid = 70
	}
	for _, t := range s.Tokens {
		radius := 0.0
		if t.OwnerAccountID == account {
			radius = t.VisionRadius * grid
		}
		if t.LightRadius*grid > radius {
			radius = t.LightRadius * grid
		}
		if radius <= 0 {
			continue
		}
		walls := s.wallsNear(t.X, t.Y, radius)
		for y := int(math.Max(0, math.Floor((t.Y-radius)/step))); float64(y)*step < s.Map.Height && float64(y)*step <= t.Y+radius; y++ {
			for x := int(math.Max(0, math.Floor((t.X-radius)/step))); float64(x)*step < s.Map.Width && float64(x)*step <= t.X+radius; x++ {
				px, py := (float64(x)+.5)*step, (float64(y)+.5)*step
				if math.Hypot(px-t.X, py-t.Y) <= radius && !blockedByWalls(t.X, t.Y, px, py, walls) {
					visible[cellKey(x, y)] = true
				}
			}
		}
	}
	for key := range s.Explored[account] {
		explored[key] = true
	}
	for key := range visible {
		explored[key] = true
	}
	if len(s.Fog) > 0 {
		for y := 0; y < int(math.Ceil(s.Map.Height/step)); y++ {
			for x := 0; x < int(math.Ceil(s.Map.Width/step)); x++ {
				px, py := (float64(x)+.5)*step, (float64(y)+.5)*step
				reveal := false
				hide := false
				for _, f := range s.Fog {
					if insideFog(f, px, py) {
						if f.Mode == "reveal" {
							reveal = true
						}
						if f.Mode == "hide" {
							hide = true
						}
					}
				}
				if reveal && !hide {
					visible[cellKey(x, y)] = true
					explored[cellKey(x, y)] = true
				}
				if hide {
					delete(visible, cellKey(x, y))
				}
			}
		}
	}
	if account != "" {
		for _, token := range s.Tokens {
			if token.Hidden || token.OwnerAccountID != account {
				continue
			}
			half := float64(min(max(token.Size, 1), maxOwnerFootprint)) * grid / 2
			for y := max(0, int(math.Floor((token.Y-half)/step))); float64(y)*step < token.Y+half && float64(y)*step < s.Map.Height; y++ {
				for x := max(0, int(math.Floor((token.X-half)/step))); float64(x)*step < token.X+half && float64(x)*step < s.Map.Width; x++ {
					key := cellKey(x, y)
					visible[key] = true
					explored[key] = true
				}
			}
		}
	}
	return visible, explored
}
func (s State) exploredForView(explored map[string]bool) map[string]bool {
	view := make(map[string]bool, len(explored))
	for key := range explored {
		view[key] = true
	}
	if s.Map == nil {
		return view
	}
	hasHide := false
	for _, f := range s.Fog {
		if f.Mode == "hide" {
			hasHide = true
			break
		}
	}
	if !hasHide {
		return view
	}
	for y := 0; y < int(math.Ceil(s.Map.Height/visionCell)); y++ {
		for x := 0; x < int(math.Ceil(s.Map.Width/visionCell)); x++ {
			px, py := (float64(x)+.5)*visionCell, (float64(y)+.5)*visionCell
			for _, f := range s.Fog {
				if f.Mode == "hide" && insideFog(f, px, py) {
					delete(view, cellKey(x, y))
					break
				}
			}
		}
	}
	return view
}
func insideFog(f Fog, x, y float64) bool {
	if f.Shape == "rect" && len(f.Points) > 1 {
		a, b := f.Points[0], f.Points[1]
		return x >= math.Min(a[0], b[0]) && x <= math.Max(a[0], b[0]) && y >= math.Min(a[1], b[1]) && y <= math.Max(a[1], b[1])
	}
	inside := false
	for i, j := 0, len(f.Points)-1; i < len(f.Points); j, i = i, i+1 {
		a, b := f.Points[i], f.Points[j]
		if (a[1] > y) != (b[1] > y) && x < (b[0]-a[0])*(y-a[1])/(b[1]-a[1])+a[0] {
			inside = !inside
		}
	}
	return inside
}
func (s State) wallsNear(x, y, radius float64) []Wall {
	walls := make([]Wall, 0, len(s.Walls))
	for _, w := range s.Walls {
		if x+radius < math.Min(w.X1, w.X2) || x-radius > math.Max(w.X1, w.X2) || y+radius < math.Min(w.Y1, w.Y2) || y-radius > math.Max(w.Y1, w.Y2) {
			continue
		}
		walls = append(walls, w)
	}
	return walls
}
func blockedByWalls(x1, y1, x2, y2 float64, walls []Wall) bool {
	for _, w := range walls {
		if segmentsCross(x1, y1, x2, y2, w.X1, w.Y1, w.X2, w.Y2) {
			return true
		}
	}
	return false
}
func segmentsCross(ax, ay, bx, by, cx, cy, dx, dy float64) bool {
	orient := func(px, py, qx, qy, rx, ry float64) float64 { return (qx-px)*(ry-py) - (qy-py)*(rx-px) }
	a, b := orient(ax, ay, bx, by, cx, cy), orient(ax, ay, bx, by, dx, dy)
	c, d := orient(cx, cy, dx, dy, ax, ay), orient(cx, cy, dx, dy, bx, by)
	if a*b < 0 && c*d < 0 {
		return true
	}
	onSegment := func(px, py, qx, qy, rx, ry float64) bool {
		return rx >= math.Min(px, qx)-1e-9 && rx <= math.Max(px, qx)+1e-9 && ry >= math.Min(py, qy)-1e-9 && ry <= math.Max(py, qy)+1e-9
	}
	return math.Abs(a) < 1e-9 && onSegment(ax, ay, bx, by, cx, cy) || math.Abs(b) < 1e-9 && onSegment(ax, ay, bx, by, dx, dy) || math.Abs(c) < 1e-9 && onSegment(cx, cy, dx, dy, ax, ay) || math.Abs(d) < 1e-9 && onSegment(cx, cy, dx, dy, bx, by)
}

func Apply(s *State, role Role, account string, msg Message) (Event, error) {
	if s.Tokens == nil {
		s.Tokens = map[string]Token{}
	}
	if s.Explored == nil {
		s.Explored = map[string]map[string]bool{}
	}
	if s.Walls == nil {
		s.Walls = []Wall{}
	}
	if s.Assets == nil {
		s.Assets = map[string]AssetPlacement{}
	}
	if role != DM && role != Player {
		return Event{}, errors.New("invalid role")
	}
	var value map[string]json.RawMessage
	if err := json.Unmarshal(msg.Payload, &value); err != nil {
		return Event{}, errors.New("invalid payload")
	}
	decode := func(dst any) error { return json.Unmarshal(msg.Payload, dst) }
	if msg.Type == "sync" {
		if len(value) != 0 {
			return Event{}, errors.New("sync takes no payload")
		}
		return Event{Type: "snapshot"}, nil
	}
	if role == Player && !playerTypes[msg.Type] && !stringsHas(msg.Type, "combat.") && !stringsHas(msg.Type, "drawing.") {
		return Event{}, errors.New("players may only move visible tokens")
	}
	var payload any
	var err error
	switch msg.Type {
	case "asset.add":
		var p AssetPlacement
		if decode(&p) != nil || invalidNull(value, "size") || p.ID == "" || p.AssetID == "" || p.Image == "" || (p.Kind != "effect" && p.Kind != "prop") || !validSize(s.Map, p.Size) || !finite(p.X) || !finite(p.Y) {
			return Event{}, errors.New("invalid asset placement")
		}
		if len(s.Assets) >= maxPlacements {
			return Event{}, errors.New("too many placements")
		}
		if _, ok := s.Assets[p.ID]; ok {
			return Event{}, errors.New("asset placement already exists")
		}
		p.X, p.Y = place(s.Map, p.X, p.Y, p.Size)
		if s.Map == nil {
			p.X, p.Y = (math.Floor(p.X/70)+.5)*70, (math.Floor(p.Y/70)+.5)*70
		}
		s.Assets[p.ID] = p
		payload = p
	case "asset.update":
		var p struct {
			ID   string   `json:"id"`
			X    *float64 `json:"x,omitempty"`
			Y    *float64 `json:"y,omitempty"`
			Size *int     `json:"size,omitempty"`
			Free bool     `json:"free,omitempty"`
		}
		if decode(&p) != nil || invalidNull(value, "size") || p.ID == "" {
			return Event{}, errors.New("invalid asset update")
		}
		if p.Free && role != DM {
			return Event{}, errOffGrid
		}
		item, ok := s.Assets[p.ID]
		if !ok {
			return Event{}, errors.New("asset placement not found")
		}
		if p.Size != nil {
			if !validSize(s.Map, *p.Size) {
				return Event{}, errors.New("invalid asset size")
			}
			item.Size = *p.Size
		}
		if p.X != nil {
			item.X = *p.X
		}
		if p.Y != nil {
			item.Y = *p.Y
		}
		if !finite(item.X) || !finite(item.Y) {
			return Event{}, errors.New("invalid asset position")
		}
		if p.Free {
			item.X, item.Y = placeFree(s.Map, item.X, item.Y, item.Size)
			p.X, p.Y = &item.X, &item.Y
		} else if p.Size != nil || p.X != nil || p.Y != nil {
			item.X, item.Y = place(s.Map, item.X, item.Y, item.Size)
			if s.Map == nil {
				item.X, item.Y = (math.Floor(item.X/70)+.5)*70, (math.Floor(item.Y/70)+.5)*70
			}
			p.X, p.Y = &item.X, &item.Y
		}
		s.Assets[p.ID] = item
		payload = p
	case "asset.remove":
		var p struct {
			ID string `json:"id"`
		}
		if decode(&p) != nil || p.ID == "" {
			return Event{}, errors.New("invalid asset removal")
		}
		if _, ok := s.Assets[p.ID]; !ok {
			return Event{}, errors.New("asset placement not found")
		}
		delete(s.Assets, p.ID)
		payload = p
	case "combat.add", "combat.start", "combat.roll", "combat.update", "combat.remove", "combat.move", "combat.conditions", "combat.turn", "combat.clear":
		payload, err = applyCombat(s, role, account, msg)
		if err != nil {
			return Event{}, err
		}
	case "token.add":
		var t Token
		if decode(&t) != nil || invalidNull(value, "size") || t.ID == "" || t.Name == "" || !finite(t.X) || !finite(t.Y) || !validSize(s.Map, t.Size) || t.MaxHP < 0 || t.CurrentHP < 0 || t.CurrentHP > t.MaxHP || !validRadius(t.LightRadius) || !validRadius(t.VisionRadius) || !validAuras(t.Auras) {
			return Event{}, errors.New("invalid token")
		}
		if !validConditions(t.Conditions) {
			return Event{}, errors.New("invalid token")
		}
		if t.Auras == nil {
			t.Auras = []Aura{}
		}
		if t.Conditions == nil {
			t.Conditions = []string{}
		}
		if len(s.Tokens) >= maxTokens {
			return Event{}, errors.New("too many tokens")
		}
		if _, ok := s.Tokens[t.ID]; ok {
			return Event{}, errors.New("token already exists")
		}
		var free bool
		if raw, ok := value["free"]; ok && json.Unmarshal(raw, &free) != nil {
			return Event{}, errors.New("invalid token")
		}
		t.X, t.Y = place(s.Map, t.X, t.Y, t.Size)
		if free {
			t.X, t.Y = freeSpot(s, t.X, t.Y, t.Size)
		}
		s.Tokens[t.ID] = t
		payload = t
	case "token.move":
		var p struct {
			ID   string  `json:"id"`
			X    float64 `json:"x"`
			Y    float64 `json:"y"`
			Free bool    `json:"free,omitempty"`
		}
		if decode(&p) != nil || p.ID == "" || !finite(p.X) || !finite(p.Y) {
			return Event{}, errors.New("invalid token move")
		}
		if p.Free && role != DM {
			return Event{}, errOffGrid
		}
		if p.X, p.Y, err = moveToken(s, s.canSee(role, account), p.ID, p.X, p.Y, p.Free); err != nil {
			return Event{}, err
		}
		payload = p
	case "token.update":
		if payload, err = updateToken(s, role, account, s.canSee(role, account), msg.Payload); err != nil {
			return Event{}, err
		}
	case "token.remove":
		var p struct {
			ID string `json:"id"`
		}
		if decode(&p) != nil || p.ID == "" {
			return Event{}, errors.New("invalid token remove")
		}
		if err = removeToken(s, role, account, s.canSee(role, account), p.ID); err != nil {
			return Event{}, err
		}
		payload = p
	case "tokens.move":
		var p struct {
			Moves []struct {
				ID string  `json:"id"`
				X  float64 `json:"x"`
				Y  float64 `json:"y"`
			} `json:"moves"`
			Free bool `json:"free,omitempty"`
		}
		if decode(&p) != nil {
			return Event{}, errors.New("invalid token move")
		}
		if p.Free && role != DM {
			return Event{}, errOffGrid
		}
		sees := s.canSee(role, account)
		err = batch(s, len(p.Moves), func(next *State, i int) (err error) {
			m := &p.Moves[i]
			if m.ID == "" || !finite(m.X) || !finite(m.Y) {
				return errors.New("invalid token move")
			}
			m.X, m.Y, err = moveToken(next, sees, m.ID, m.X, m.Y, p.Free)
			return err
		})
		if err != nil {
			return Event{}, err
		}
		payload = p
	case "tokens.update":
		var p struct {
			Updates []json.RawMessage `json:"updates"`
		}
		if decode(&p) != nil {
			return Event{}, errors.New("invalid token update")
		}
		sees := s.canSee(role, account)
		out := make([]any, len(p.Updates))
		err = batch(s, len(p.Updates), func(next *State, i int) (err error) {
			out[i], err = updateToken(next, role, account, sees, p.Updates[i])
			return err
		})
		if err != nil {
			return Event{}, err
		}
		payload = map[string]any{"updates": out}
	case "tokens.remove", "tokens.duplicate":
		var p struct {
			IDs []string `json:"ids"`
		}
		if decode(&p) != nil {
			return Event{}, errors.New("invalid token batch")
		}
		sees := s.canSee(role, account)
		copies := make([]Token, len(p.IDs))
		err = batch(s, len(p.IDs), func(next *State, i int) (err error) {
			if msg.Type == "tokens.remove" {
				return removeToken(next, role, account, sees, p.IDs[i])
			}
			copies[i], err = duplicateToken(next, role, account, sees, p.IDs[i])
			return err
		})
		if err != nil {
			return Event{}, err
		}
		if msg.Type == "tokens.remove" {
			payload = p
		} else {
			payload = map[string]any{"tokens": copies}
		}
	case "fog.add":
		var f Fog
		if decode(&f) != nil || f.ID == "" || (f.Mode != "reveal" && f.Mode != "hide") || (f.Shape != "rect" && f.Shape != "poly") || len(f.Points) < 1 {
			return Event{}, errors.New("invalid fog shape")
		}
		if len(s.Fog) >= maxFog {
			return Event{}, errors.New("too many fog shapes")
		}
		for _, existing := range s.Fog {
			if existing.ID == f.ID {
				return Event{}, errors.New("fog shape already exists")
			}
		}
		s.Fog = append(s.Fog, f)
		payload = f
	case "fog.clear":
		if len(value) != 0 {
			return Event{}, errors.New("fog.clear takes no payload")
		}
		s.Fog = []Fog{}
		payload = struct{}{}
	case "fog.remove":
		var p struct {
			ID string `json:"id"`
		}
		if decode(&p) != nil || p.ID == "" {
			return Event{}, errors.New("invalid fog remove")
		}
		found := false
		for i := range s.Fog {
			if s.Fog[i].ID == p.ID {
				s.Fog = append(s.Fog[:i], s.Fog[i+1:]...)
				found = true
				break
			}
		}
		if !found {
			return Event{}, errors.New("fog shape not found")
		}
		payload = p
	case "wall.add":
		var w Wall
		if decode(&w) != nil || w.ID == "" || !finite(w.X1) || !finite(w.Y1) || !finite(w.X2) || !finite(w.Y2) || w.X1 == w.X2 && w.Y1 == w.Y2 {
			return Event{}, errors.New("invalid wall")
		}
		if len(s.Walls) >= maxWalls {
			return Event{}, errors.New("too many walls")
		}
		for _, old := range s.Walls {
			if old.ID == w.ID {
				return Event{}, errors.New("wall already exists")
			}
		}
		s.Walls = append(s.Walls, w)
		payload = w
	case "wall.remove":
		var p struct {
			ID string `json:"id"`
		}
		if decode(&p) != nil || p.ID == "" {
			return Event{}, errors.New("invalid wall remove")
		}
		found := false
		for i, w := range s.Walls {
			if w.ID == p.ID {
				s.Walls = append(s.Walls[:i], s.Walls[i+1:]...)
				found = true
				break
			}
		}
		if !found {
			return Event{}, errors.New("wall not found")
		}
		payload = p
	case "drawing.add":
		var d Drawing
		if decode(&d) != nil || !validDrawing(d) {
			return Event{}, errors.New("invalid drawing")
		}
		if len(s.Drawings) >= maxDrawings {
			return Event{}, errors.New("too many drawings")
		}
		for _, existing := range s.Drawings {
			if existing.ID == d.ID {
				return Event{}, errors.New("drawing already exists")
			}
		}
		d.Owner = account
		s.Drawings = append(s.Drawings, d)
		payload = d
	case "drawing.remove":
		var p struct {
			ID string `json:"id"`
		}
		if decode(&p) != nil || p.ID == "" {
			return Event{}, errors.New("invalid drawing remove")
		}
		found := false
		for i := range s.Drawings {
			if s.Drawings[i].ID == p.ID {
				if role != DM && (s.Drawings[i].Owner == "" || s.Drawings[i].Owner != account) {
					return Event{}, errors.New("players may only remove their own drawings")
				}
				s.Drawings = append(s.Drawings[:i], s.Drawings[i+1:]...)
				found = true
				break
			}
		}
		if !found {
			return Event{}, errors.New("drawing not found")
		}
		payload = p
	case "drawing.move":
		var p struct {
			ID string  `json:"id"`
			DX float64 `json:"dx"`
			DY float64 `json:"dy"`
		}
		if decode(&p) != nil || p.ID == "" || !finite(p.DX) || !finite(p.DY) {
			return Event{}, errors.New("invalid drawing move")
		}
		i := slices.IndexFunc(s.Drawings, func(d Drawing) bool { return d.ID == p.ID })
		if i < 0 {
			return Event{}, errors.New("drawing not found")
		}
		d := s.Drawings[i]
		if role != DM && (d.Owner == "" || d.Owner != account) {
			return Event{}, errors.New("players may only move their own drawings")
		}
		in := func(x, y float64) bool {
			return s.Map == nil || (x >= 0 && y >= 0 && x <= s.Map.Width && y <= s.Map.Height)
		}
		var moved [][]float64
		for _, q := range d.Points {
			moved = append(moved, []float64{q[0] + p.DX, q[1] + p.DY})
			if !in(q[0]+p.DX, q[1]+p.DY) {
				return Event{}, errors.New("drawing must stay on the map")
			}
		}
		d.Points = moved
		if d.Kind == "text" {
			d.X, d.Y = d.X+p.DX, d.Y+p.DY
			if !in(d.X, d.Y) {
				return Event{}, errors.New("drawing must stay on the map")
			}
		}
		s.Drawings[i] = d
		payload = p
	case "drawing.clear":
		var p struct {
			Mine  bool   `json:"mine"`
			Owner string `json:"owner"`
		}
		if decode(&p) != nil {
			return Event{}, errors.New("invalid drawing clear")
		}
		if role != DM && !p.Mine {
			return Event{}, errors.New("players may only clear their own drawings")
		}
		// The event names the owner so clients drop the same drawings.
		p.Owner = account
		keep := []Drawing{}
		for _, d := range s.Drawings {
			if p.Mine && d.Owner != account {
				keep = append(keep, d)
			}
		}
		s.Drawings = keep
		payload = p
	case "map.set":
		var m Map
		if decode(&m) != nil || m.URL == "" || !finite(m.Width) || !finite(m.Height) || !finite(m.Grid) || !finite(m.FeetPerGrid) || m.Width <= 0 || m.Height <= 0 || m.Grid <= 0 || m.FeetPerGrid <= 0 || !validOffset(m.GridOffsetX, m.Grid) || !validOffset(m.GridOffsetY, m.Grid) {
			return Event{}, errors.New("invalid map")
		}
		if len(msg.Walls) > maxWalls {
			return Event{}, errors.New("too many walls")
		}
		s.Map = &m
		s.Walls = append([]Wall{}, msg.Walls...)
		s.Drawings = []Drawing{}
		s.Explored = map[string]map[string]bool{}
		payload = struct {
			Map
			Walls []Wall `json:"walls"`
		}{m, s.Walls}
	case "map.settings":
		if s.Map == nil {
			return Event{}, errors.New("map is not set")
		}
		var p struct {
			Grid        *float64 `json:"grid"`
			GridOffsetX *float64 `json:"gridOffsetX"`
			GridOffsetY *float64 `json:"gridOffsetY"`
			GridVisible *bool    `json:"gridVisible"`
			Snap        *bool    `json:"snap"`
		}
		if decode(&p) != nil || (p.Grid == nil && p.GridOffsetX == nil && p.GridOffsetY == nil && p.GridVisible == nil && p.Snap == nil) {
			return Event{}, errors.New("invalid map settings")
		}
		for key := range value {
			if key != "grid" && key != "gridOffsetX" && key != "gridOffsetY" && key != "gridVisible" && key != "snap" {
				return Event{}, errors.New("invalid map settings")
			}
		}
		m := *s.Map
		if p.Grid != nil {
			if !finite(*p.Grid) || *p.Grid <= 0 {
				return Event{}, errors.New("invalid grid size")
			}
			m.Grid = *p.Grid
			// A smaller grid keeps the offset inside one cell unless the message sets it.
			m.GridOffsetX = math.Mod(m.GridOffsetX, m.Grid)
			m.GridOffsetY = math.Mod(m.GridOffsetY, m.Grid)
		}
		if p.GridOffsetX != nil {
			m.GridOffsetX = *p.GridOffsetX
		}
		if p.GridOffsetY != nil {
			m.GridOffsetY = *p.GridOffsetY
		}
		if !validOffset(m.GridOffsetX, m.Grid) || !validOffset(m.GridOffsetY, m.Grid) {
			return Event{}, errors.New("invalid grid offset")
		}
		if p.GridVisible != nil {
			m.GridVisible = *p.GridVisible
		}
		if p.Snap != nil {
			m.Snap = *p.Snap
		}
		for _, token := range s.Tokens {
			if !validSize(&m, token.Size) {
				return Event{}, errors.New("grid size does not fit tokens")
			}
		}
		for _, asset := range s.Assets {
			if !validSize(&m, asset.Size) {
				return Event{}, errors.New("grid size does not fit placements")
			}
		}
		*s.Map = m
		payload = m
	default:
		return Event{}, fmt.Errorf("unknown message type %q", msg.Type)
	}
	s.Rev++
	b, _ := json.Marshal(payload)
	return Event{Rev: s.Rev, Type: msg.Type, Payload: b}, nil
}

func finite(v float64) bool { return !math.IsNaN(v) && !math.IsInf(v, 0) }
func invalidNull(value map[string]json.RawMessage, key string) bool {
	return string(value[key]) == "null"
}

// maxRadius is the largest light, vision, or aura radius in squares.
const maxRadius = 60

// maxAuras is the most auras one token may have.
const maxAuras = 4

func validRadius(v float64) bool { return finite(v) && v >= 0 && v <= maxRadius }
func validAuras(auras []Aura) bool {
	if len(auras) > maxAuras {
		return false
	}
	for _, a := range auras {
		if !validRadius(a.Radius) || len(a.Color) != 7 || a.Color[0] != '#' {
			return false
		}
		if _, err := strconv.ParseUint(a.Color[1:], 16, 24); err != nil {
			return false
		}
	}
	return true
}

func validSize(m *Map, size int) bool {
	if size < 1 {
		return false
	}
	if m == nil {
		return true
	}
	grid := m.Grid
	if grid <= 0 {
		grid = 70
	}
	return float64(size)*grid <= m.Width && float64(size)*grid <= m.Height
}

func place(m *Map, x, y float64, size int) (float64, float64) {
	if m == nil {
		return x, y
	}
	grid := m.Grid
	if grid <= 0 {
		grid = 70
	}
	axis := func(v, bound, offset float64) float64 {
		half := float64(size) * grid / 2
		if m.Snap {
			index := math.Floor((v-offset-half)/grid + .5)
			index = math.Max(0, math.Min(index, math.Floor((bound-offset-float64(size)*grid)/grid)))
			return offset + index*grid + half
		}
		return math.Max(half, math.Min(v, bound-half))
	}
	return axis(x, m.Width, m.GridOffsetX), axis(y, m.Height, m.GridOffsetY)
}

var errOffGrid = errors.New("only the DM may place off grid")

// placeFree clamps a point to the map without snapping it to the grid.
func placeFree(m *Map, x, y float64, size int) (float64, float64) {
	if m == nil {
		return x, y
	}
	free := *m
	free.Snap = false
	return place(&free, x, y, size)
}

// validOffset reports whether a grid offset is finite and inside one cell.
func validOffset(offset, grid float64) bool {
	return finite(offset) && offset >= 0 && offset < grid
}

// freeSpot returns the nearest position to (x, y), in whole grid steps, where a
// token of the given size overlaps no other token and fits on the map.
// It returns (x, y) when no such position exists.
func freeSpot(s *State, x, y float64, size int) (float64, float64) {
	grid, rings := 70.0, 50
	if s.Map != nil {
		if s.Map.Grid > 0 {
			grid = s.Map.Grid
		}
		rings = int(math.Ceil(math.Max(s.Map.Width, s.Map.Height) / grid))
	}
	half := float64(size) * grid / 2
	free := func(cx, cy float64) bool {
		if s.Map != nil && (cx-half < -1e-6 || cy-half < -1e-6 || cx+half > s.Map.Width+1e-6 || cy+half > s.Map.Height+1e-6) {
			return false
		}
		for _, other := range s.Tokens {
			reach := float64(size+max(other.Size, 1))*grid/2 - 1e-6
			if math.Abs(cx-other.X) < reach && math.Abs(cy-other.Y) < reach {
				return false
			}
		}
		return true
	}
	bestX, bestY, best := x, y, math.Inf(1)
	for r := 0; r <= rings && float64(r)*grid < best; r++ {
		for i := -r; i <= r; i++ {
			for j := -r; j <= r; j++ {
				if max(abs(i), abs(j)) != r {
					continue
				}
				cx, cy := x+float64(i)*grid, y+float64(j)*grid
				if d := math.Hypot(cx-x, cy-y); d < best && free(cx, cy) {
					bestX, bestY, best = cx, cy, d
				}
			}
		}
	}
	return bestX, bestY
}

func abs(v int) int {
	if v < 0 {
		return -v
	}
	return v
}
