package room

import (
	"crypto/rand"
	"encoding/json"
	"errors"
	"math/big"
	"sort"
	"strings"
)

type Condition struct {
	Label  string `json:"label"`
	Rounds int    `json:"rounds"`
}

type Entry struct {
	ID         string      `json:"id"`
	Name       string      `json:"name"`
	Init       int         `json:"init"`
	Mod        int         `json:"mod"`
	TokenID    string      `json:"tokenId,omitempty"`
	Hidden     bool        `json:"hidden"`
	Owner      string      `json:"owner"`
	Conditions []Condition `json:"conditions"`
}

type Combat struct {
	Round   int     `json:"round"`
	Active  string  `json:"active"`
	Masked  bool    `json:"masked,omitempty"`
	Entries []Entry `json:"entries"`
}

const maxCombatEntries = 100

func (c Combat) For(role Role) Combat {
	if role == DM {
		return c
	}
	out := c
	out.Entries = make([]Entry, 0, len(c.Entries))
	activeHidden := false
	for _, entry := range c.Entries {
		if entry.Hidden {
			if entry.ID == c.Active {
				activeHidden = true
			}
			continue
		}
		out.Entries = append(out.Entries, entry)
	}
	if activeHidden {
		out.Active = ""
		out.Masked = true
	} else {
		out.Masked = false
	}
	return out
}

func applyCombat(s *State, role Role, account string, msg Message) (any, error) {
	var p struct {
		ID         string                       `json:"id"`
		Name       *string                      `json:"name"`
		Init       *int                         `json:"init"`
		Mod        int                          `json:"mod"`
		TokenID    *string                      `json:"tokenId"`
		Hidden     *bool                        `json:"hidden"`
		Dir        int                          `json:"dir"`
		Action     string                       `json:"action"`
		Conditions []Condition                  `json:"conditions"`
		IDs        []string                     `json:"ids"`
		Entries    []map[string]json.RawMessage `json:"entries"`
	}
	if json.Unmarshal(msg.Payload, &p) != nil {
		return nil, errors.New("invalid combat payload")
	}
	c := &s.Combat
	index := func(id string) int {
		for i := range c.Entries {
			if c.Entries[i].ID == id {
				return i
			}
		}
		return -1
	}
	owned := func(i int) bool { return i >= 0 && role == Player && c.Entries[i].Owner == account }
	if role == Player && account == "" {
		return nil, errors.New("player account required")
	}
	switch msg.Type {
	case "combat.add":
		if len(c.Entries) >= maxCombatEntries {
			return nil, errors.New("too many combat entries")
		}
		if p.ID == "" || p.Name == nil || strings.TrimSpace(*p.Name) == "" || p.Init == nil || index(p.ID) >= 0 || p.Mod < -20 || p.Mod > 20 {
			return nil, errors.New("invalid combat entry")
		}
		e := Entry{ID: p.ID, Name: strings.TrimSpace(*p.Name), Init: *p.Init, Mod: p.Mod, Owner: account, Conditions: []Condition{}}
		if role == DM {
			if p.TokenID != nil {
				e.TokenID = *p.TokenID
				if e.TokenID != "" {
					t, ok := s.Tokens[e.TokenID]
					if !ok {
						return nil, errors.New("token not found")
					}
					// The token's player owns the entry, so they get their turn.
					if t.OwnerAccountID != "" {
						e.Owner = t.OwnerAccountID
					}
				}
			}
			if p.Hidden != nil {
				e.Hidden = *p.Hidden
			} else if t, ok := s.Tokens[e.TokenID]; ok {
				e.Hidden = t.Hidden
			}
		} else if p.TokenID != nil && *p.TokenID != "" {
			return nil, errors.New("players cannot link tokens")
		}
		pos := len(c.Entries)
		for i, old := range c.Entries {
			if e.Init > old.Init {
				pos = i
				break
			}
		}
		c.Entries = append(c.Entries, Entry{})
		copy(c.Entries[pos+1:], c.Entries[pos:])
		c.Entries[pos] = e
		if c.Round > 0 && c.Active == "" {
			c.Active = e.ID
		}
		return e, nil
	case "combat.start":
		if role != DM {
			return nil, errors.New("DM only")
		}
		if len(p.Entries) == 0 {
			return nil, errors.New("no combatants")
		}
		saved := *c
		saved.Entries = append([]Entry{}, c.Entries...)
		ids := make([]string, 0, len(p.Entries))
		for _, fields := range p.Entries {
			if fields == nil {
				*c = saved
				return nil, errors.New("invalid combat entry")
			}
			// Each entry is a combat.add with init 0. The roll sets it below.
			fields["init"] = json.RawMessage("0")
			b, _ := json.Marshal(fields)
			added, err := applyCombat(s, DM, account, Message{Type: "combat.add", Payload: b})
			if err != nil {
				*c = saved
				return nil, err
			}
			ids = append(ids, added.(Entry).ID)
		}
		rollInitiative(c, ids)
		if c.Round == 0 {
			c.Round = 1
			c.Active = c.Entries[0].ID
		}
		return *c, nil
	case "combat.roll":
		ids := p.IDs
		if len(ids) == 0 {
			for i, e := range c.Entries {
				if role == DM || owned(i) {
					ids = append(ids, e.ID)
				}
			}
		}
		for _, id := range ids {
			if i := index(id); i < 0 || (role == Player && !owned(i)) {
				return nil, errors.New("combat entry not found")
			}
		}
		rollInitiative(c, ids)
		return *c, nil
	case "combat.update":
		i := index(p.ID)
		if i < 0 || (role == Player && !owned(i)) {
			return nil, errors.New("combat entry not found")
		}
		if role == Player && (p.TokenID != nil || p.Hidden != nil) {
			return nil, errors.New("players cannot change combat visibility or token links")
		}
		if p.TokenID != nil && *p.TokenID != "" {
			if _, ok := s.Tokens[*p.TokenID]; !ok {
				return nil, errors.New("token not found")
			}
		}
		e := &c.Entries[i]
		if p.Name != nil {
			if strings.TrimSpace(*p.Name) == "" {
				return nil, errors.New("invalid combat name")
			}
			e.Name = strings.TrimSpace(*p.Name)
		}
		if p.TokenID != nil && role == DM {
			e.TokenID = *p.TokenID
			if t, ok := s.Tokens[e.TokenID]; ok && p.Hidden == nil {
				e.Hidden = t.Hidden
			}
		}
		if p.Hidden != nil && role == DM {
			e.Hidden = *p.Hidden
		}
		if p.Init != nil {
			e.Init = *p.Init
			moved := *e
			c.Entries = append(c.Entries[:i], c.Entries[i+1:]...)
			pos := len(c.Entries)
			for j, old := range c.Entries {
				if moved.Init > old.Init {
					pos = j
					break
				}
			}
			c.Entries = append(c.Entries, Entry{})
			copy(c.Entries[pos+1:], c.Entries[pos:])
			c.Entries[pos] = moved
		}
		return *e, nil
	case "combat.remove":
		i := index(p.ID)
		if i < 0 || (role == Player && !owned(i)) {
			return nil, errors.New("combat entry not found")
		}
		if c.Active == p.ID {
			if i+1 < len(c.Entries) {
				c.Active = c.Entries[i+1].ID
			} else if i > 0 {
				c.Active = c.Entries[0].ID
			} else {
				c.Active = ""
			}
		}
		c.Entries = append(c.Entries[:i], c.Entries[i+1:]...)
		return map[string]string{"id": p.ID}, nil
	case "combat.move":
		if role != DM || (p.Dir != -1 && p.Dir != 1) {
			return nil, errors.New("invalid combat move")
		}
		i := index(p.ID)
		j := i + p.Dir
		if i < 0 || j < 0 || j >= len(c.Entries) || c.Entries[i].Init != c.Entries[j].Init {
			return nil, errors.New("combat entries can move only past tied neighbors")
		}
		c.Entries[i], c.Entries[j] = c.Entries[j], c.Entries[i]
		return map[string]any{"id": p.ID, "dir": p.Dir}, nil
	case "combat.conditions":
		i := index(p.ID)
		if i < 0 || (role == Player && !owned(i)) {
			return nil, errors.New("combat entry not found")
		}
		if p.Conditions == nil {
			return nil, errors.New("conditions required")
		}
		for i := range p.Conditions {
			p.Conditions[i].Label = strings.TrimSpace(p.Conditions[i].Label)
			if p.Conditions[i].Label == "" || p.Conditions[i].Rounds < 0 {
				return nil, errors.New("invalid condition")
			}
		}
		c.Entries[i].Conditions = append([]Condition{}, p.Conditions...)
		return map[string]any{"id": p.ID, "conditions": c.Entries[i].Conditions}, nil
	case "combat.turn":
		if p.Action != "start" && p.Action != "next" && p.Action != "prev" && p.Action != "end" {
			return nil, errors.New("invalid turn action")
		}
		if role == Player && !(p.Action == "next" && index(c.Active) >= 0 && owned(index(c.Active))) {
			return nil, errors.New("player may only end their own turn")
		}
		if p.Action == "end" {
			if role != DM {
				return nil, errors.New("DM only")
			}
			c.Active = ""
			c.Round = 0
		} else if p.Action == "start" {
			if role != DM {
				return nil, errors.New("DM only")
			}
			if len(c.Entries) == 0 {
				return nil, errors.New("no combatants")
			}
			c.Round = 1
			c.Active = c.Entries[0].ID
		} else if len(c.Entries) > 0 {
			i := index(c.Active)
			if i < 0 {
				return nil, errors.New("combat has not started")
			}
			if p.Action == "next" {
				kept := make([]Condition, 0, len(c.Entries[i].Conditions))
				for _, condition := range c.Entries[i].Conditions {
					if condition.Rounds > 0 {
						condition.Rounds--
						if condition.Rounds == 0 {
							continue
						}
					}
					kept = append(kept, condition)
				}
				c.Entries[i].Conditions = kept
				if i+1 == len(c.Entries) {
					c.Active = c.Entries[0].ID
					c.Round++
				} else {
					c.Active = c.Entries[i+1].ID
				}
			} else if i == 0 {
				c.Active = c.Entries[len(c.Entries)-1].ID
				if c.Round > 1 {
					c.Round--
				}
			} else {
				c.Active = c.Entries[i-1].ID
			}
		}
		return *c, nil
	case "combat.clear":
		if role != DM {
			return nil, errors.New("DM only")
		}
		*c = Combat{Entries: []Entry{}}
		return struct{}{}, nil
	}
	return nil, errors.New("unknown combat message")
}

// rollInitiative sets each listed entry to 1d20 plus its modifier, then sorts by initiative.
// Ties keep their order. The active turn stays with the same entry.
func rollInitiative(c *Combat, ids []string) {
	roll := map[string]bool{}
	for _, id := range ids {
		roll[id] = true
	}
	for i := range c.Entries {
		if roll[c.Entries[i].ID] {
			n, _ := rand.Int(rand.Reader, big.NewInt(20))
			c.Entries[i].Init = int(n.Int64()) + 1 + c.Entries[i].Mod
		}
	}
	sort.SliceStable(c.Entries, func(a, b int) bool { return c.Entries[a].Init > c.Entries[b].Init })
}
