package room

import (
	"crypto/rand"
	"encoding/json"
	"errors"
	"maps"
	"math"
	"slices"
	"strconv"
	"strings"
	"unicode/utf8"
)

// playerTypes are the non-combat, non-drawing messages a player may send.
// Room checks the capability. The token functions check ownership and fields.
var playerTypes = map[string]bool{"token.move": true, "token.update": true, "token.remove": true, "tokens.move": true, "tokens.update": true, "tokens.remove": true, "tokens.duplicate": true}

// playerFields are the token.update fields an owner may change.
var playerFields = map[string]bool{"id": true, "name": true, "size": true, "conditions": true, "lightRadius": true, "auras": true}

// canSee reports whether the sender can see a token. It computes player vision once.
func (s State) canSee(role Role, account string) func(Token) bool {
	if role == DM {
		return func(Token) bool { return true }
	}
	if s.Map == nil {
		return func(t Token) bool { return !t.Hidden }
	}
	visible, _ := s.visibleCells(account)
	return func(t Token) bool {
		return !t.Hidden && visible[cellKey(int(math.Floor(t.X/visionCell)), int(math.Floor(t.Y/visionCell)))]
	}
}

func owns(role Role, account string, t Token) bool {
	return role == DM || account != "" && t.OwnerAccountID == account
}

// batch runs fn for items 0..n-1 on a copy of the tokens and combat entries.
// Any error leaves s unchanged.
func batch(s *State, n int, fn func(next *State, i int) error) error {
	if n < 1 || n > maxBatch {
		return errors.New("invalid token batch")
	}
	next := *s
	next.Tokens = maps.Clone(s.Tokens)
	next.Combat.Entries = slices.Clone(s.Combat.Entries)
	for i := range n {
		if err := fn(&next, i); err != nil {
			return err
		}
	}
	*s = next
	return nil
}

func moveToken(s *State, sees func(Token) bool, id string, x, y float64, free bool) (float64, float64, error) {
	t, ok := s.Tokens[id]
	if !ok || !sees(t) {
		return 0, 0, errors.New("token not found")
	}
	if t.Locked {
		return 0, 0, errors.New("token is locked")
	}
	if free {
		t.X, t.Y = placeFree(s.Map, x, y, t.Size)
	} else {
		t.X, t.Y = place(s.Map, x, y, t.Size)
	}
	s.Tokens[id] = t
	return t.X, t.Y, nil
}

func updateToken(s *State, role Role, account string, sees func(Token) bool, raw json.RawMessage) (any, error) {
	var value map[string]json.RawMessage
	var p struct {
		ID             string    `json:"id"`
		X              *float64  `json:"x,omitempty"`
		Y              *float64  `json:"y,omitempty"`
		Name           *string   `json:"name,omitempty"`
		Hidden         *bool     `json:"hidden,omitempty"`
		Locked         *bool     `json:"locked,omitempty"`
		Image          *string   `json:"image,omitempty"`
		OwnerAccountID *string   `json:"ownerAccountId,omitempty"`
		CurrentHP      *int      `json:"currentHp,omitempty"`
		MaxHP          *int      `json:"maxHp,omitempty"`
		LightRadius    *float64  `json:"lightRadius,omitempty"`
		VisionRadius   *float64  `json:"visionRadius,omitempty"`
		Auras          *[]Aura   `json:"auras,omitempty"`
		Size           *int      `json:"size,omitempty"`
		Conditions     *[]string `json:"conditions,omitempty"`
	}
	if json.Unmarshal(raw, &value) != nil || json.Unmarshal(raw, &p) != nil || invalidNull(value, "size") || p.ID == "" {
		return nil, errors.New("invalid token update")
	}
	t, ok := s.Tokens[p.ID]
	if !ok || !sees(t) {
		return nil, errors.New("token not found")
	}
	if role == Player {
		if !owns(role, account, t) {
			return nil, errors.New("players may only edit their own tokens")
		}
		for key := range value {
			if !playerFields[key] {
				return nil, errors.New("players may change only name, size, conditions, light, and auras")
			}
		}
	}
	if p.Name != nil {
		if n := utf8.RuneCountInString(strings.TrimSpace(*p.Name)); n == 0 || n > 100 {
			return nil, errors.New("invalid token name")
		}
		t.Name = strings.TrimSpace(*p.Name)
	}
	if p.Hidden != nil {
		t.Hidden = *p.Hidden
	}
	if p.Locked != nil {
		t.Locked = *p.Locked
	}
	if p.Image != nil {
		t.Image = *p.Image
	}
	if p.OwnerAccountID != nil {
		t.OwnerAccountID = *p.OwnerAccountID
	}
	if p.CurrentHP != nil {
		t.CurrentHP = *p.CurrentHP
	}
	if p.MaxHP != nil {
		t.MaxHP = *p.MaxHP
	}
	if p.LightRadius != nil {
		t.LightRadius = *p.LightRadius
	}
	if p.VisionRadius != nil {
		t.VisionRadius = *p.VisionRadius
	}
	if p.Auras != nil {
		t.Auras = *p.Auras
	}
	if p.Conditions != nil {
		if !validConditions(*p.Conditions) {
			return nil, errors.New("invalid token conditions")
		}
		t.Conditions = *p.Conditions
	}
	if (p.X != nil || p.Y != nil) && t.Locked {
		return nil, errors.New("token is locked")
	}
	if p.X != nil {
		t.X = *p.X
	}
	if p.Y != nil {
		t.Y = *p.Y
	}
	if !finite(t.X) || !finite(t.Y) {
		return nil, errors.New("invalid token position")
	}
	if p.Size != nil {
		if !validSize(s.Map, *p.Size) {
			return nil, errors.New("invalid token size")
		}
		t.Size = *p.Size
	}
	if p.X != nil || p.Y != nil || p.Size != nil {
		t.X, t.Y = place(s.Map, t.X, t.Y, t.Size)
		p.X, p.Y = &t.X, &t.Y
	}
	if t.Auras == nil {
		t.Auras = []Aura{}
	}
	if t.Conditions == nil {
		t.Conditions = []string{}
	}
	if tooLarge(t) {
		return nil, errors.New("radius too large")
	}
	if t.MaxHP < 0 || t.CurrentHP < 0 || t.CurrentHP > t.MaxHP || !validRadius(t.LightRadius) || !validRadius(t.VisionRadius) || !validAuras(t.Auras) {
		return nil, errors.New("invalid token properties")
	}
	if p.Name != nil {
		p.Name = &t.Name
	}
	s.Tokens[p.ID] = t
	return p, nil
}

func removeToken(s *State, role Role, account string, sees func(Token) bool, id string) error {
	t, ok := s.Tokens[id]
	if !ok || !sees(t) {
		return errors.New("token not found")
	}
	if !owns(role, account, t) {
		return errors.New("players may only remove their own tokens")
	}
	delete(s.Tokens, id)
	for i := range s.Combat.Entries {
		if s.Combat.Entries[i].TokenID == id {
			s.Combat.Entries[i].TokenID = ""
		}
	}
	return nil
}

// duplicateToken copies a token one grid cell right and down, with a new ID and a numbered name.
func duplicateToken(s *State, role Role, account string, sees func(Token) bool, id string) (Token, error) {
	t, ok := s.Tokens[id]
	if !ok || !sees(t) {
		return Token{}, errors.New("token not found")
	}
	if !owns(role, account, t) {
		return Token{}, errors.New("players may only duplicate their own tokens")
	}
	if len(s.Tokens) >= maxTokens {
		return Token{}, errors.New("too many tokens")
	}
	grid := 70.0
	if s.Map != nil && s.Map.Grid > 0 {
		grid = s.Map.Grid
	}
	t.ID = rand.Text()
	t.Name = copyName(t.Name, s.Tokens)
	t.Locked = false
	t.X, t.Y = place(s.Map, t.X+grid, t.Y+grid, t.Size)
	t.Auras = slices.Clone(t.Auras)
	t.Conditions = slices.Clone(t.Conditions)
	s.Tokens[t.ID] = t
	return t, nil
}

// copyName returns "Name N" with the lowest N from 2 that no token uses. "Goblin 2" copies as "Goblin 3".
func copyName(name string, tokens map[string]Token) string {
	if i := strings.LastIndexByte(name, ' '); i > 0 {
		if _, err := strconv.Atoi(name[i+1:]); err == nil {
			name = name[:i]
		}
	}
	taken := map[string]bool{}
	for _, t := range tokens {
		taken[t.Name] = true
	}
	n := 2
	for taken[name+" "+strconv.Itoa(n)] {
		n++
	}
	return name + " " + strconv.Itoa(n)
}

// tooLarge reports whether any radius on t is finite and over maxRadius.
func tooLarge(t Token) bool {
	over := func(v float64) bool { return finite(v) && v > maxRadius }
	for _, a := range t.Auras {
		if over(a.Radius) {
			return true
		}
	}
	return over(t.LightRadius) || over(t.VisionRadius)
}
