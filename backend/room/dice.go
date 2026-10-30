package room

import (
	"crypto/rand"
	"errors"
	"fmt"
	"math/big"
	"regexp"
	"strconv"
	"strings"
	"time"
)

var diceExpression = regexp.MustCompile(`^(?:(\d{1,2})?)d(\d{1,3})([+-]\d{1,3})?$`)

type DiceRoll struct {
	ID              string    `json:"id"`
	RollerAccountID string    `json:"roller_account_id"`
	RollerName      string    `json:"roller_name"`
	Expression      string    `json:"expression"`
	Dice            []int     `json:"dice"`
	Modifier        int       `json:"modifier"`
	Total           int       `json:"total"`
	CreatedAt       time.Time `json:"created_at"`
}

func RollDice(expression string) (DiceRoll, error) {
	input := strings.TrimSpace(expression)
	matches := diceExpression.FindStringSubmatch(input)
	if matches == nil {
		return DiceRoll{}, errors.New("use dS or NdS with one optional modifier")
	}
	count := 1
	if matches[1] != "" {
		count, _ = strconv.Atoi(matches[1])
	}
	sides, _ := strconv.Atoi(matches[2])
	modifier := 0
	if matches[3] != "" {
		modifier, _ = strconv.Atoi(matches[3])
	}
	if count < 1 || count > 20 || sides < 2 || sides > 100 || modifier < -100 || modifier > 100 {
		return DiceRoll{}, errors.New("dice must be 1 to 20, sides 2 to 100, and modifier -100 to 100")
	}
	normalized := fmt.Sprintf("%dd%d", count, sides)
	if modifier > 0 {
		normalized += fmt.Sprintf("+%d", modifier)
	} else if modifier < 0 {
		normalized += strconv.Itoa(modifier)
	}
	roll := DiceRoll{Expression: normalized, Dice: make([]int, count), Modifier: modifier}
	for i := range roll.Dice {
		n, err := rand.Int(rand.Reader, big.NewInt(int64(sides)))
		if err != nil {
			return DiceRoll{}, fmt.Errorf("roll die: %w", err)
		}
		roll.Dice[i] = int(n.Int64()) + 1
		roll.Total += roll.Dice[i]
	}
	roll.Total += modifier
	return roll, nil
}
