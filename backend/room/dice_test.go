package room

import (
	"encoding/json"
	"testing"
)

func TestValidateRollTotalsAndNormalizes(t *testing.T) {
	cases := []struct {
		expression, mode string
		faces            []int
		want             string
		total, kept      int
	}{
		{"d20", "", []int{14}, "1d20", 14, 0},
		{"2d6+3", "", []int{2, 5}, "2d6+3", 10, 0},
		{"20d100-100", "", make([]int, 20), "", 0, 0},
		{"1d20+5", "adv", []int{4, 17}, "2d20kh1+5", 22, 1},
		{"d20", "dis", []int{4, 17}, "2d20kl1", 4, 0},
		{"2d20kh1", "", []int{15, 9}, "2d20kh1", 15, 0},
		{"2d20kl1-2", "", []int{15, 9}, "2d20kl1-2", 7, 1},
		{"2d20kh1", "adv", []int{9, 9}, "2d20kh1", 9, 0},
		{"2d20+d6+3", "", []int{4, 17, 6}, "2d20+1d6+3", 30, 0},
		{"d8+d8", "", []int{1, 8}, "1d8+1d8", 9, 0},
	}
	for _, c := range cases {
		faces := append([]int{}, c.faces...)
		if c.expression == "20d100-100" {
			for i := range faces {
				faces[i] = 1
			}
			c.want, c.total = "20d100-100", -80
		}
		roll, err := ValidateRoll(c.expression, c.mode, faces, nil)
		if err != nil {
			t.Fatalf("%s: %v", c.expression, err)
		}
		if roll.Expression != c.want || roll.Total != c.total || roll.KeptIndex != c.kept {
			t.Errorf("%s/%s: got %+v", c.expression, c.mode, roll)
		}
	}
}

func TestValidateRollRejectsInvalidInput(t *testing.T) {
	bad := []struct {
		expression, mode string
		faces            []int
	}{
		{"", "", []int{1}}, {"d1", "", []int{1}}, {"d101", "", []int{1}}, {"0d6", "", nil}, {"21d6", "", make([]int, 21)},
		{"2d6+101", "", []int{1, 1}}, {"d6+d4", "", []int{1}}, {"d6+d4", "", []int{1, 5}}, {"10d6+11d4", "", make([]int, 21)}, {"d20+d6", "adv", []int{1, 2, 3}}, {"2d20+d6kh1", "", []int{1, 2, 3}}, {"d6+", "", []int{1}}, {"2d6+1+2", "", []int{1, 1}}, {"2 d6", "", []int{1, 1}},
		{"d6", "", []int{7}}, {"d6", "", []int{0}}, {"2d6", "", []int{3}}, {"2d6", "", []int{1, 2, 3}},
		{"d20", "luck", []int{5}}, {"d6", "adv", []int{1, 2}}, {"3d20", "adv", []int{1, 2}},
		{"2d6kh1", "", []int{1, 2}}, {"2d20kh1", "dis", []int{1, 2}}, {"d20", "adv", []int{1}}, {"d20", "adv", []int{1, 21}},
	}
	for _, c := range bad {
		if _, err := ValidateRoll(c.expression, c.mode, c.faces, nil); err == nil {
			t.Errorf("ValidateRoll(%q,%q,%v) succeeded", c.expression, c.mode, c.faces)
		}
	}
	if _, err := ValidateRoll("d20", "", []int{5}, json.RawMessage(`{bad`)); err == nil {
		t.Error("invalid throws accepted")
	}
	if _, err := ValidateRoll("d20", "", []int{5}, make(json.RawMessage, maxThrowsBytes+1)); err == nil {
		t.Error("oversize throws accepted")
	}
}

func TestValidateRollParseExpressionLimits(t *testing.T) {
	for _, ok := range []string{"20d6", "1d100+100", "1d2-100", "2d20kh1+5", "d6+d8"} {
		if _, err := ParseExpression(ok); err != nil {
			t.Errorf("%s: %v", ok, err)
		}
	}
	for _, bad := range []string{"0d6", "21d6", "1d6+101", "10d6+11d4", "1d1", "1d101", "2d6kh1", "x"} {
		if _, err := ParseExpression(bad); err == nil {
			t.Errorf("%s accepted", bad)
		}
	}
	parsed, _ := ParseExpression("2d8+1d10-3")
	if len(parsed.Terms) != 2 || parsed.Terms[1] != (DiceTerm{1, 10}) || parsed.Modifier != -3 || parsed.Keep != "" {
		t.Fatalf("parsed %+v", parsed)
	}
}
