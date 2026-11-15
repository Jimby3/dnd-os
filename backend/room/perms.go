package room

import "fmt"

const (
	CapTokenMove   = "token.move"
	CapDiceRoll    = "dice.roll"
	CapCombat      = "combat"
	CapMapMeasure  = "map.measure"
	CapQuestStatus = "quest.status"
	CapMapPointer  = "map.pointer"
	CapChat        = "chat"
	CapChatPrivate = "chat.private"
	CapDrawing     = "drawing"
	// Owners may rename, resize, and set conditions on their tokens.
	CapTokenEdit = "token.edit"
	// Owners may duplicate and delete their tokens.
	CapTokenCreate = "token.create"
)

var Known = map[string]bool{CapTokenMove: true, CapDiceRoll: true, CapCombat: true, CapMapMeasure: true, CapQuestStatus: true, CapMapPointer: true, CapChat: true, CapChatPrivate: true, CapDrawing: true, CapTokenEdit: true, CapTokenCreate: true}

type Perms struct {
	Defaults  map[string]bool            `json:"defaults"`
	Overrides map[string]map[string]bool `json:"overrides"`
}

func (p Perms) Allowed(account, capability string) bool {
	if override, ok := p.Overrides[account][capability]; ok {
		return override
	}
	if allowed, ok := p.Defaults[capability]; ok {
		return allowed
	}
	return true
}

func (p Perms) Effective(account string) map[string]bool {
	effective := make(map[string]bool, len(Known))
	for capability := range Known {
		effective[capability] = p.Allowed(account, capability)
	}
	return effective
}

func (p Perms) Validate() error {
	for capability := range p.Defaults {
		if !Known[capability] {
			return fmt.Errorf("unknown capability: %s", capability)
		}
	}
	for account, overrides := range p.Overrides {
		if account == "" {
			return fmt.Errorf("override account is required")
		}
		for capability := range overrides {
			if !Known[capability] {
				return fmt.Errorf("unknown capability: %s", capability)
			}
		}
	}
	return nil
}
