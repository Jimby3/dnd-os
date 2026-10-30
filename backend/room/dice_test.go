package room

import "testing"

func TestRollDiceBoundsAndNormalization(t *testing.T) {
	for _, expression := range []string{"d20", "2d6+3", "20d100-100", "1d2+100", "1d2-100"} {
		t.Run(expression, func(t *testing.T) {
			roll, err := RollDice(expression)
			if err != nil {
				t.Fatal(err)
			}
			if len(roll.Dice) < 1 || len(roll.Dice) > 20 {
				t.Fatalf("dice count: %v", roll.Dice)
			}
			if roll.Expression == "" {
				t.Fatal("missing normalized expression")
			}
			total := roll.Modifier
			for _, face := range roll.Dice {
				if face < 1 || face > 100 {
					t.Fatalf("face out of range: %d", face)
				}
				total += face
			}
			if total != roll.Total {
				t.Fatalf("total %d does not match %d", roll.Total, total)
			}
		})
	}
	roll, err := RollDice("d20")
	if err != nil || roll.Expression != "1d20" {
		t.Fatalf("normalized d20: %+v, %v", roll, err)
	}
}

func TestRollDiceRejectsInvalidInput(t *testing.T) {
	for _, expression := range []string{"", "d1", "d101", "0d6", "21d6", "2d6+101", "d6-101", "d6+d4", "2d6+1+2", "2 d6", "100d6"} {
		if _, err := RollDice(expression); err == nil {
			t.Errorf("RollDice(%q) succeeded", expression)
		}
	}
}
