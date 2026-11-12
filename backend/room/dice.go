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

// A pool is dice terms joined by "+", then an optional keep suffix (single 2d20 only) and one signed modifier.
var diceExpression = regexp.MustCompile(`^((?:\d{1,2})?d\d{1,3}(?:\+(?:\d{1,2})?d\d{1,3})*)(k[hl]1)?([+-]\d{1,3})?$`)
var diceTerm = regexp.MustCompile(`^(\d{1,2})?d(\d{1,3})$`)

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
		return DiceRoll{}, errors.New("use NdS terms joined by + with one optional modifier")
	}
	var counts, sides []int
	total := 0
	for _, term := range strings.Split(matches[1], "+") {
		m := diceTerm.FindStringSubmatch(term)
		count := 1
		if m[1] != "" {
			count, _ = strconv.Atoi(m[1])
		}
		s, _ := strconv.Atoi(m[2])
		if count < 1 || s < 2 || s > 100 {
			return DiceRoll{}, errors.New("dice must be 1 to 20, sides 2 to 100, and modifier -100 to 100")
		}
		counts, sides = append(counts, count), append(sides, s)
		total += count
	}
	modifier := 0
	if matches[3] != "" {
		modifier, _ = strconv.Atoi(matches[3])
	}
	if total > 20 || modifier < -100 || modifier > 100 {
		return DiceRoll{}, errors.New("dice must be 1 to 20, sides 2 to 100, and modifier -100 to 100")
	}
	switch mode {
	case "", "adv", "dis":
	default:
		return DiceRoll{}, errors.New("mode must be adv or dis")
	}
	single20 := len(sides) == 1 && sides[0] == 20
	keep := map[string]string{"kh1": "adv", "kl1": "dis"}[matches[2]]
	if keep != "" {
		if !single20 || counts[0] != 2 {
			return DiceRoll{}, errors.New("keep highest or lowest works only on 2d20")
		}
		if mode != "" && mode != keep {
			return DiceRoll{}, errors.New("mode does not match the keep notation")
		}
		mode = keep
	}
	if mode != "" {
		if !single20 || counts[0] > 2 {
			return DiceRoll{}, errors.New("advantage and disadvantage need a d20")
		}
		counts[0], total = 2, 2
	}
	if len(faces) != total {
		return DiceRoll{}, fmt.Errorf("expected %d faces, got %d", total, len(faces))
	}
	terms := make([]string, len(sides))
	at := 0
	for i, s := range sides {
		terms[i] = fmt.Sprintf("%dd%d", counts[i], s)
		for range counts[i] {
			if faces[at] < 1 || faces[at] > s {
				return DiceRoll{}, errors.New("face out of range")
			}
			at++
		}
	}
	if len(throws) > maxThrowsBytes {
		return DiceRoll{}, errors.New("throw data too large")
	}
	if len(throws) > 0 && !json.Valid(throws) {
		return DiceRoll{}, errors.New("invalid throw data")
	}
	normalized := strings.Join(terms, "+")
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
