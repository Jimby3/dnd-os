package room

import (
	"encoding/json"
	"errors"
	"fmt"
	"math"
	"strings"
	"unicode/utf8"
)

type Role string

const (
	DM     Role = "dm"
	Player Role = "player"
)

type Map struct {
	URL    string  `json:"url"`
	Width  float64 `json:"width"`
	Height float64 `json:"height"`
	Grid   float64 `json:"grid"`
}
type Token struct {
	ID     string  `json:"id"`
	Name   string  `json:"name"`
	X      float64 `json:"x"`
	Y      float64 `json:"y"`
	Hidden bool    `json:"hidden"`
	Image  string  `json:"image,omitempty"`
}
type Fog struct {
	ID     string      `json:"id"`
	Mode   string      `json:"mode"`
	Shape  string      `json:"shape"`
	Points [][]float64 `json:"points"`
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
}

const (
	maxDrawings     = 200
	maxStrokePoints = 500
	maxNoteRunes    = 200
)

var drawColors = map[string]bool{"#f5f5f5": true, "#e5484d": true, "#f5a524": true, "#30a46c": true, "#3e63dd": true, "#8e4ec6": true}
var drawWidths = map[float64]bool{2: true, 4: true, 8: true}

func finite(v ...float64) bool {
	for _, f := range v {
		if math.IsNaN(f) || math.IsInf(f, 0) {
			return false
		}
	}
	return true
}

func validDrawing(d Drawing) bool {
	if d.ID == "" || len(d.ID) > 64 || !drawColors[d.Color] {
		return false
	}
	switch d.Kind {
	case "stroke":
		if !drawWidths[d.Width] || len(d.Points) < 2 || len(d.Points) > maxStrokePoints || d.Text != "" {
			return false
		}
		for _, p := range d.Points {
			if len(p) != 2 || !finite(p[0], p[1]) {
				return false
			}
		}
		return true
	case "text":
		n := utf8.RuneCountInString(strings.TrimSpace(d.Text))
		return n > 0 && utf8.RuneCountInString(d.Text) <= maxNoteRunes && finite(d.X, d.Y) && d.Points == nil && d.Width == 0
	}
	return false
}

type State struct {
	Rev      int64            `json:"rev"`
	Map      *Map             `json:"map"`
	Tokens   map[string]Token `json:"tokens"`
	Fog      []Fog            `json:"fog"`
	Drawings []Drawing        `json:"drawings"`
	Combat   Combat           `json:"combat"`
}
type Message struct {
	Type    string          `json:"type"`
	Payload json.RawMessage `json:"payload"`
}
type Event struct {
	Rev     int64           `json:"rev"`
	Type    string          `json:"type"`
	Payload json.RawMessage `json:"payload"`
}

func Empty() State {
	return State{Tokens: map[string]Token{}, Fog: []Fog{}, Drawings: []Drawing{}, Combat: Combat{Entries: []Entry{}}}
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

func Apply(s *State, role Role, account string, msg Message) (Event, error) {
	if s.Tokens == nil {
		s.Tokens = map[string]Token{}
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
	if role == Player && msg.Type != "token.move" && !stringsHas(msg.Type, "combat.") && !stringsHas(msg.Type, "drawing.") {
		return Event{}, errors.New("players may only move visible tokens")
	}
	var payload any
	var err error
	switch msg.Type {
	case "combat.add", "combat.update", "combat.remove", "combat.move", "combat.conditions", "combat.turn", "combat.clear":
		payload, err = applyCombat(s, role, account, msg)
		if err != nil {
			return Event{}, err
		}
	case "token.add":
		var t Token
		if decode(&t) != nil || t.ID == "" || t.Name == "" {
			return Event{}, errors.New("invalid token")
		}
		if _, ok := s.Tokens[t.ID]; ok {
			return Event{}, errors.New("token already exists")
		}
		s.Tokens[t.ID] = t
		payload = t
	case "token.move":
		var p struct {
			ID string  `json:"id"`
			X  float64 `json:"x"`
			Y  float64 `json:"y"`
		}
		if decode(&p) != nil || p.ID == "" {
			return Event{}, errors.New("invalid token move")
		}
		t, ok := s.Tokens[p.ID]
		if !ok || (role == Player && t.Hidden) {
			return Event{}, errors.New("token not found")
		}
		t.X, t.Y = p.X, p.Y
		s.Tokens[p.ID] = t
		payload = p
	case "token.update":
		var p struct {
			ID     string  `json:"id"`
			Name   *string `json:"name,omitempty"`
			Hidden *bool   `json:"hidden,omitempty"`
			Image  *string `json:"image,omitempty"`
		}
		if decode(&p) != nil || p.ID == "" {
			return Event{}, errors.New("invalid token update")
		}
		t, ok := s.Tokens[p.ID]
		if !ok {
			return Event{}, errors.New("token not found")
		}
		if p.Name != nil {
			t.Name = *p.Name
		}
		if p.Hidden != nil {
			t.Hidden = *p.Hidden
		}
		if p.Image != nil {
			t.Image = *p.Image
		}
		s.Tokens[p.ID] = t
		payload = p
	case "token.remove":
		var p struct {
			ID string `json:"id"`
		}
		if decode(&p) != nil || p.ID == "" {
			return Event{}, errors.New("invalid token remove")
		}
		if _, ok := s.Tokens[p.ID]; !ok {
			return Event{}, errors.New("token not found")
		}
		delete(s.Tokens, p.ID)
		for i := range s.Combat.Entries {
			if s.Combat.Entries[i].TokenID == p.ID {
				s.Combat.Entries[i].TokenID = ""
			}
		}
		payload = p
	case "fog.add":
		var f Fog
		if decode(&f) != nil || f.ID == "" || (f.Mode != "reveal" && f.Mode != "hide") || (f.Shape != "rect" && f.Shape != "poly") || len(f.Points) < 1 {
			return Event{}, errors.New("invalid fog shape")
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
				s.Drawings = append(s.Drawings[:i], s.Drawings[i+1:]...)
				found = true
				break
			}
		}
		if !found {
			return Event{}, errors.New("drawing not found")
		}
		payload = p
	case "map.set":
		var m Map
		if decode(&m) != nil || m.URL == "" || m.Width <= 0 || m.Height <= 0 || m.Grid < 0 {
			return Event{}, errors.New("invalid map")
		}
		s.Map = &m
		s.Drawings = []Drawing{}
		payload = m
	default:
		return Event{}, fmt.Errorf("unknown message type %q", msg.Type)
	}
	s.Rev++
	b, _ := json.Marshal(payload)
	return Event{Rev: s.Rev, Type: msg.Type, Payload: b}, nil
}
