package room

import (
	"encoding/json"
	"errors"
	"fmt"
)

type Role string

const (
	DM     Role = "dm"
	Player Role = "player"
)

type Map struct {
	URL         string  `json:"url"`
	Width       float64 `json:"width"`
	Height      float64 `json:"height"`
	Grid        float64 `json:"grid"`
	FeetPerGrid float64 `json:"feetPerGrid"`
}

func (m *Map) UnmarshalJSON(data []byte) error {
	var value struct {
		URL         string   `json:"url"`
		Width       float64  `json:"width"`
		Height      float64  `json:"height"`
		Grid        float64  `json:"grid"`
		FeetPerGrid *float64 `json:"feetPerGrid"`
	}
	if err := json.Unmarshal(data, &value); err != nil {
		return err
	}
	m.URL, m.Width, m.Height, m.Grid = value.URL, value.Width, value.Height, value.Grid
	m.FeetPerGrid = 5
	if value.FeetPerGrid != nil {
		m.FeetPerGrid = *value.FeetPerGrid
	}
	return nil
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
type State struct {
	Rev    int64            `json:"rev"`
	Map    *Map             `json:"map"`
	Tokens map[string]Token `json:"tokens"`
	Fog    []Fog            `json:"fog"`
	Combat Combat           `json:"combat"`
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
	return State{Tokens: map[string]Token{}, Fog: []Fog{}, Combat: Combat{Entries: []Entry{}}}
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
	if role == Player && msg.Type != "token.move" && !stringsHas(msg.Type, "combat.") {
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
	case "map.set":
		var m Map
		if decode(&m) != nil || m.URL == "" || m.Width <= 0 || m.Height <= 0 || m.Grid <= 0 || m.FeetPerGrid <= 0 {
			return Event{}, errors.New("invalid map")
		}
		s.Map = &m
		payload = m
	default:
		return Event{}, fmt.Errorf("unknown message type %q", msg.Type)
	}
	s.Rev++
	b, _ := json.Marshal(payload)
	return Event{Rev: s.Rev, Type: msg.Type, Payload: b}, nil
}
