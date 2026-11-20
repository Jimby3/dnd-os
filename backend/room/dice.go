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
	SheetDetails    *SheetDetails   `json:"sheet_details,omitempty"`
	CreatedAt       time.Time       `json:"created_at"`
}

// SheetModifier is one named part of a sheet roll's constant.
type SheetModifier struct {
	Label string `json:"label"`
	Value int    `json:"value"`
}

// SheetHealth is the health change a sheet roll applied.
type SheetHealth struct {
	Kind          string `json:"kind"`
	Contributions []int  `json:"contributions,omitempty"`
	HealingRolled int    `json:"healing_rolled,omitempty"`
	HPBefore      int    `json:"hp_before"`
	HPAfter       int    `json:"hp_after"`
	HPGained      int    `json:"hp_gained"`
	HitDice       string `json:"hit_dice,omitempty"`
	Successes     int    `json:"death_save_successes"`
	Failures      int    `json:"death_save_failures"`
	Outcome       string `json:"outcome,omitempty"`
}

// SheetDetails is a snapshot of the sheet field a roll came from.
type SheetDetails struct {
	SheetID       string          `json:"sheet_id"`
	CharacterName string          `json:"character_name"`
	Selector      string          `json:"selector"`
	Label         string          `json:"label"`
	Modifiers     []SheetModifier `json:"modifiers"`
	Health        *SheetHealth    `json:"health,omitempty"`
}

// DiceTerm is one NdS pool of an expression.
type DiceTerm struct{ Count, Sides int }

// Expression is a parsed dice expression that is inside the board limits.
type Expression struct {
	Terms    []DiceTerm
	Keep     string // "", "adv", or "dis" from a kh1 or kl1 suffix
	Modifier int
}

var errDiceLimits = errors.New("dice must be 1 to 20, sides 2 to 100, and modifier -100 to 100")

// ParseExpression checks the syntax and board limits of an expression without faces.
func ParseExpression(expression string) (Expression, error) {
	matches := diceExpression.FindStringSubmatch(strings.TrimSpace(expression))
	if matches == nil {
		return Expression{}, errors.New("use NdS terms joined by + with one optional modifier")
	}
	var parsed Expression
	total := 0
	for _, term := range strings.Split(matches[1], "+") {
		m := diceTerm.FindStringSubmatch(term)
		count := 1
		if m[1] != "" {
			count, _ = strconv.Atoi(m[1])
		}
		s, _ := strconv.Atoi(m[2])
		if count < 1 || s < 2 || s > 100 {
			return Expression{}, errDiceLimits
		}
		parsed.Terms = append(parsed.Terms, DiceTerm{count, s})
		total += count
	}
	if matches[3] != "" {
		parsed.Modifier, _ = strconv.Atoi(matches[3])
	}
	if total > 20 || parsed.Modifier < -100 || parsed.Modifier > 100 {
		return Expression{}, errDiceLimits
	}
	parsed.Keep = map[string]string{"kh1": "adv", "kl1": "dis"}[matches[2]]
	if parsed.Keep != "" && (len(parsed.Terms) != 1 || parsed.Terms[0] != DiceTerm{2, 20}) {
		return Expression{}, errors.New("keep highest or lowest works only on 2d20")
	}
	return parsed, nil
}

// ValidateRoll checks a roll reported by the roller's client and computes its total.
// The client's physics simulation decides the faces. The server only checks ranges.
func ValidateRoll(expression, mode string, faces []int, throws json.RawMessage) (DiceRoll, error) {
	parsed, err := ParseExpression(expression)
	if err != nil {
		return DiceRoll{}, err
	}
	var counts, sides []int
	total := 0
	for _, term := range parsed.Terms {
		counts, sides = append(counts, term.Count), append(sides, term.Sides)
		total += term.Count
	}
	modifier := parsed.Modifier
	switch mode {
	case "", "adv", "dis":
	default:
		return DiceRoll{}, errors.New("mode must be adv or dis")
	}
	single20 := len(sides) == 1 && sides[0] == 20
	if keep := parsed.Keep; keep != "" {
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
