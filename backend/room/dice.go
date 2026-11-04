package room

import (
	"encoding/json"
	"errors"
	"fmt"
	"regexp"
	"strconv"
	"strings"
	"time"
)

var diceExpression = regexp.MustCompile(`^(?:(\d{1,2})?)d(\d{1,3})(k[hl]1)?([+-]\d{1,3})?$`)

const maxThrowsBytes = 64 * 1024

type DiceRoll struct {
	ID              string          `json:"id"`
	RollerAccountID string          `json:"roller_account_id"`
	RollerName      string          `json:"roller_name"`
	Expression      string          `json:"expression"`
	Dice            []int           `json:"dice"`
	Modifier        int             `json:"modifier"`
	Total           int             `json:"total"`
	Mode            string          `json:"mode,omitempty"`
	KeptIndex       int             `json:"kept_index"`
	Hidden          bool            `json:"hidden"`
	Throws          json.RawMessage `json:"throws,omitempty"`
	CreatedAt       time.Time       `json:"created_at"`
}

// ValidateRoll checks a roll reported by the roller's client and computes its total.
// The client's physics simulation decides the faces. The server only checks ranges.
func ValidateRoll(expression, mode string, faces []int, throws json.RawMessage) (DiceRoll, error) {
	matches := diceExpression.FindStringSubmatch(strings.TrimSpace(expression))
	if matches == nil {
		return DiceRoll{}, errors.New("use dS or NdS with one optional modifier")
	}
	count := 1
	if matches[1] != "" {
		count, _ = strconv.Atoi(matches[1])
	}
	sides, _ := strconv.Atoi(matches[2])
	modifier := 0
	if matches[4] != "" {
		modifier, _ = strconv.Atoi(matches[4])
	}
	if count < 1 || count > 20 || sides < 2 || sides > 100 || modifier < -100 || modifier > 100 {
		return DiceRoll{}, errors.New("dice must be 1 to 20, sides 2 to 100, and modifier -100 to 100")
	}
	switch mode {
	case "", "adv", "dis":
	default:
		return DiceRoll{}, errors.New("mode must be adv or dis")
	}
	keep := map[string]string{"kh1": "adv", "kl1": "dis"}[matches[3]]
	if keep != "" {
		if count != 2 || sides != 20 {
			return DiceRoll{}, errors.New("keep highest or lowest works only on 2d20")
		}
		if mode != "" && mode != keep {
			return DiceRoll{}, errors.New("mode does not match the keep notation")
		}
		mode = keep
	}
	if mode != "" {
		if sides != 20 || count > 2 {
			return DiceRoll{}, errors.New("advantage and disadvantage need a d20")
		}
		count = 2
	}
	if len(faces) != count {
		return DiceRoll{}, fmt.Errorf("expected %d faces, got %d", count, len(faces))
	}
	for _, face := range faces {
		if face < 1 || face > sides {
			return DiceRoll{}, errors.New("face out of range")
		}
	}
	if len(throws) > maxThrowsBytes {
		return DiceRoll{}, errors.New("throw data too large")
	}
	if len(throws) > 0 && !json.Valid(throws) {
		return DiceRoll{}, errors.New("invalid throw data")
	}
	normalized := fmt.Sprintf("%dd%d", count, sides)
	roll := DiceRoll{Dice: append([]int{}, faces...), Modifier: modifier, Mode: mode, Throws: throws}
	if mode != "" {
		normalized += map[string]string{"adv": "kh1", "dis": "kl1"}[mode]
		if (mode == "adv" && faces[1] > faces[0]) || (mode == "dis" && faces[1] < faces[0]) {
			roll.KeptIndex = 1
		}
		roll.Total = faces[roll.KeptIndex]
	} else {
		for _, face := range faces {
			roll.Total += face
		}
	}
	if modifier > 0 {
		normalized += fmt.Sprintf("+%d", modifier)
	} else if modifier < 0 {
		normalized += strconv.Itoa(modifier)
	}
	roll.Expression = normalized
	roll.Total += modifier
	return roll, nil
}
