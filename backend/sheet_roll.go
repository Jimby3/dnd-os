package main

import (
	"errors"
	"fmt"
	"math"
	"regexp"
	"sort"
	"strconv"
	"strings"

	"dnd-os/backend/room"
)

// ErrInvalidRoll is a roll request the saved sheet cannot satisfy.
var ErrInvalidRoll = errors.New("invalid roll")

// RollAction is one roll a sheet offers. The server resolves it from saved data only.
type RollAction struct {
	Selector    string               `json:"selector"`
	Label       string               `json:"label"`
	Expression  string               `json:"expression"`
	Modifiers   []room.SheetModifier `json:"modifiers"`
	Modes       []string             `json:"modes"`
	Unavailable string               `json:"unavailable,omitempty"`
	// HitDice holds the available Hit Dice counts by die size.
	HitDice map[int]int `json:"hit_dice,omitempty"`
	// State is "stable" or "dead" for death saves.
	State string `json:"state,omitempty"`
}

var d20Modes = []string{"", "adv", "dis"}
var normalModes = []string{""}
var rollLists = []string{"attacks", "spells", "equipment", "features", "proficiencies", "resources"}

func (d SheetData) list(name string) []SheetEntry {
	return map[string][]SheetEntry{"attacks": d.Attacks, "spells": d.Spells, "equipment": d.Equipment,
		"features": d.Features, "proficiencies": d.Proficiencies, "resources": d.Resources}[name]
}

func titleWords(key string) string {
	words := strings.Split(key, "_")
	for i, w := range words {
		if w == "of" {
			continue
		}
		words[i] = strings.ToUpper(w[:1]) + w[1:]
	}
	return strings.Join(words, " ")
}

func d20Action(selector, label string, mods []room.SheetModifier) RollAction {
	sum := 0
	for _, m := range mods {
		sum += m.Value
	}
	return RollAction{Selector: selector, Label: label, Expression: withConstant("1d20", sum), Modifiers: mods, Modes: d20Modes}
}

func withConstant(dice string, n int) string {
	if n > 0 {
		return dice + "+" + strconv.Itoa(n)
	}
	if n < 0 {
		return dice + strconv.Itoa(n)
	}
	return dice
}

// RollCatalog lists every roll the saved sheet supports, in a stable order.
func (d SheetData) RollCatalog() []RollAction {
	m := d.Modifiers()
	var out []RollAction
	for _, a := range abilities {
		out = append(out, d20Action("ability/"+a, titleWords(a)+" check", []room.SheetModifier{{Label: titleWords(a), Value: m.Abilities[a]}}))
	}
	for _, a := range abilities {
		mods := []room.SheetModifier{{Label: titleWords(a), Value: m.Abilities[a]}}
		if d.SaveProficiencies[a] {
			mods = append(mods, room.SheetModifier{Label: "Proficiency", Value: m.Proficiency})
		}
		out = append(out, d20Action("save/"+a, titleWords(a)+" save", mods))
	}
	skills := make([]string, 0, len(skillAbility))
	for skill := range skillAbility {
		skills = append(skills, skill)
	}
	sort.Strings(skills)
	for _, skill := range skills {
		a := skillAbility[skill]
		mods := []room.SheetModifier{{Label: titleWords(a), Value: m.Abilities[a]}}
		switch d.SkillProficiencies[skill] {
		case 1:
			mods = append(mods, room.SheetModifier{Label: "Proficiency", Value: m.Proficiency})
		case 2:
			mods = append(mods, room.SheetModifier{Label: "Expertise", Value: 2 * m.Proficiency})
		}
		out = append(out, d20Action("skill/"+skill, titleWords(skill), mods))
	}
	// Matches initiativeMod in frontend/src/lib/table/combat.ts.
	initiative := room.SheetModifier{Label: "Dexterity", Value: m.Abilities["dexterity"]}
	if d.InitiativeBonus != 0 {
		initiative = room.SheetModifier{Label: "Initiative bonus", Value: d.InitiativeBonus}
	}
	out = append(out, d20Action("initiative", "Initiative", []room.SheetModifier{initiative}))
	for i, e := range d.Attacks {
		out = append(out, d20Action(fmt.Sprintf("attacks/%d/attack", i), e.Name+" attack", []room.SheetModifier{{Label: "Attack bonus", Value: e.Modifier}}))
	}
	for i, e := range d.Spells {
		if e.Modifier != 0 {
			out = append(out, d20Action(fmt.Sprintf("spells/%d/attack", i), e.Name+" attack", []room.SheetModifier{{Label: "Attack bonus", Value: e.Modifier}}))
		}
	}
	for _, list := range rollLists {
		for i, e := range d.list(list) {
			if e.Dice == "" {
				continue
			}
			label := e.Name + " roll"
			if list == "attacks" {
				label = e.Name + " damage"
			}
			action := RollAction{Selector: fmt.Sprintf("%s/%d/dice", list, i), Label: label, Expression: e.Dice, Modifiers: []room.SheetModifier{}, Modes: normalModes}
			if parsed, err := room.ParseExpression(e.Dice); err != nil {
				action.Unavailable = "This formula is outside the board limits: " + err.Error() + "."
			} else if parsed.Modifier != 0 {
				action.Modifiers = []room.SheetModifier{{Label: "Bonus", Value: parsed.Modifier}}
			}
			out = append(out, action)
		}
	}
	return append(out, d.hitDiceAction(), d.deathSaveAction())
}

// resolveRoll finds a catalog action by selector.
func (d SheetData) resolveRoll(selector string) (RollAction, bool) {
	for _, a := range d.RollCatalog() {
		if a.Selector == selector {
			return a, true
		}
	}
	return RollAction{}, false
}

var hitDieTerm = regexp.MustCompile(`^(\d*)d(6|8|10|12)$`)
var errHitDiceText = errors.New("Write Hit Dice as counts like 3d8 + 2d10 to spend them from the sheet.")

// parseHitDice reads "3d8 + 2d10" into counts by die size. Empty text is an empty pool.
func parseHitDice(text string) (map[int]int, error) {
	pool := map[int]int{}
	compact := strings.ToLower(strings.Join(strings.Fields(text), ""))
	if compact == "" {
		return pool, nil
	}
	for _, term := range strings.Split(compact, "+") {
		m := hitDieTerm.FindStringSubmatch(term)
		if m == nil {
			return nil, errHitDiceText
		}
		count := 1
		if m[1] != "" {
			var err error
			count, err = strconv.Atoi(m[1])
			if err != nil {
				return nil, errHitDiceText
			}
		}
		sides, _ := strconv.Atoi(m[2])
		if count > math.MaxInt-pool[sides] {
			return nil, errHitDiceText
		}
		if count > 0 {
			pool[sides] += count
		}
	}
	return pool, nil
}

func sortedSides(counts map[int]int) []int {
	sides := make([]int, 0, len(counts))
	for s, n := range counts {
		if n > 0 {
			sides = append(sides, s)
		}
	}
	sort.Ints(sides)
	return sides
}

// hitDiceText writes positive counts in ascending die size, like 2d8+1d10.
func hitDiceText(counts map[int]int) string {
	terms := []string{}
	for _, s := range sortedSides(counts) {
		terms = append(terms, fmt.Sprintf("%dd%d", counts[s], s))
	}
	return strings.Join(terms, "+")
}

func (d SheetData) dead() bool { return d.DeathSaveFailures >= 3 }

func (d SheetData) hitDiceAction() RollAction {
	con := d.Modifiers().Abilities["constitution"]
	action := RollAction{Selector: "hit_dice", Label: "Hit Dice", Modifiers: []room.SheetModifier{{Label: "Constitution per die", Value: con}}, Modes: normalModes}
	pool, err := parseHitDice(d.HitDice)
	switch {
	case err != nil:
		action.Unavailable = err.Error()
	case len(pool) == 0:
		action.Unavailable = "No Hit Dice remain."
	case d.dead():
		action.Unavailable = "The character is dead."
	default:
		action.HitDice = pool
	}
	return action
}

func (d SheetData) deathSaveAction() RollAction {
	action := RollAction{Selector: "death_save", Label: "Death save", Expression: "1d20", Modifiers: []room.SheetModifier{}, Modes: d20Modes}
	switch {
	case d.DeathSaveFailures >= 3:
		action.State, action.Unavailable = "dead", "The character is dead."
	case d.DeathSaveSuccesses >= 3:
		action.State, action.Unavailable = "stable", "The character is stable."
	case d.HitPoints > 0:
		action.Unavailable = "Death saves are only at 0 HP."
	}
	return action
}

// selectHitDice checks a selection against the pool and returns its expression.
func selectHitDice(pool, selection map[int]int) (string, error) {
	total := 0
	for sides, n := range selection {
		if n < 0 || n > pool[sides] {
			return "", fmt.Errorf("%w: select at most the remaining d%d Hit Dice", ErrInvalidRoll, sides)
		}
		if n > 20-total {
			return "", fmt.Errorf("%w: select 1 to 20 Hit Dice", ErrInvalidRoll)
		}
		total += n
	}
	if total < 1 {
		return "", fmt.Errorf("%w: select 1 to 20 Hit Dice", ErrInvalidRoll)
	}
	return hitDiceText(selection), nil
}

// spendHitDice applies rolled Hit Dice. Faces follow the selection's ascending die order.
func (d *SheetData) spendHitDice(selection map[int]int, faces []int) room.SheetHealth {
	con := d.Modifiers().Abilities["constitution"]
	pool, _ := parseHitDice(d.HitDice)
	h := room.SheetHealth{Kind: "hit_dice", HPBefore: d.HitPoints}
	for _, face := range faces {
		gain := max(0, face+con)
		h.Contributions = append(h.Contributions, gain)
		h.HealingRolled += gain
	}
	for sides, n := range selection {
		pool[sides] -= n
	}
	d.HitDice = hitDiceText(pool)
	d.heal(h.HealingRolled)
	h.HPAfter, h.HPGained, h.HitDice = d.HitPoints, d.HitPoints-h.HPBefore, d.HitDice
	h.Successes, h.Failures = d.DeathSaveSuccesses, d.DeathSaveFailures
	return h
}

// heal adds HP up to the maximum and clears death saves on recovery from 0.
func (d *SheetData) heal(amount int) {
	before := d.HitPoints
	if after := min(d.HitPointMaximum, before+amount); after > before {
		d.HitPoints = after
	}
	if before == 0 && d.HitPoints > 0 {
		d.DeathSaveSuccesses, d.DeathSaveFailures = 0, 0
	}
}

// rollDeathSave applies a death save with the kept d20 face.
func (d *SheetData) rollDeathSave(kept int) room.SheetHealth {
	h := room.SheetHealth{Kind: "death_save", HPBefore: d.HitPoints}
	switch {
	case kept == 20:
		d.HitPoints = 1
		d.DeathSaveSuccesses, d.DeathSaveFailures = 0, 0
		h.Outcome = "revived"
	case kept == 1:
		d.DeathSaveFailures = min(3, d.DeathSaveFailures+2)
		h.Outcome = "failure"
	case kept >= 10:
		d.DeathSaveSuccesses = min(3, d.DeathSaveSuccesses+1)
		h.Outcome = "success"
	default:
		d.DeathSaveFailures = min(3, d.DeathSaveFailures+1)
		h.Outcome = "failure"
	}
	if d.DeathSaveFailures >= 3 {
		h.Outcome = "dead"
	} else if d.DeathSaveSuccesses >= 3 {
		h.Outcome = "stable"
	}
	h.HPAfter, h.HPGained = d.HitPoints, d.HitPoints-h.HPBefore
	h.Successes, h.Failures = d.DeathSaveSuccesses, d.DeathSaveFailures
	return h
}
