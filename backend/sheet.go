package main

import (
	"errors"
	"fmt"
	"regexp"
	"strings"

	"dnd-os/backend/room"
)

var ErrInvalidSheet = errors.New("invalid sheet")
var ErrConflict = errors.New("stale revision or campaign slot occupied")

// ErrSlotTaken is the conflict when the owner already has an active sheet in the campaign.
var ErrSlotTaken = fmt.Errorf("%w: campaign slot occupied", ErrConflict)

var abilities = []string{"strength", "dexterity", "constitution", "intelligence", "wisdom", "charisma"}
var skillAbility = map[string]string{
	"acrobatics": "dexterity", "animal_handling": "wisdom", "arcana": "intelligence",
	"athletics": "strength", "deception": "charisma", "history": "intelligence",
	"insight": "wisdom", "intimidation": "charisma", "investigation": "intelligence",
	"medicine": "wisdom", "nature": "intelligence", "perception": "wisdom",
	"performance": "charisma", "persuasion": "charisma", "religion": "intelligence",
	"sleight_of_hand": "dexterity", "stealth": "dexterity", "survival": "wisdom",
}

type SheetEntry struct {
	Name     string `json:"name"`
	Detail   string `json:"detail,omitempty"`
	Dice     string `json:"dice,omitempty"`
	Modifier int    `json:"modifier,omitempty"`
}
type SheetData struct {
	Version            int             `json:"version"`
	Name               string          `json:"name"`
	Species            string          `json:"species,omitempty"`
	Background         string          `json:"background,omitempty"`
	Classes            string          `json:"classes,omitempty"`
	Level              int             `json:"level"`
	Experience         int             `json:"experience,omitempty"`
	Alignment          string          `json:"alignment,omitempty"`
	Abilities          map[string]int  `json:"abilities"`
	SaveProficiencies  map[string]bool `json:"save_proficiencies,omitempty"`
	SkillProficiencies map[string]int  `json:"skill_proficiencies,omitempty"`
	ArmorClass         int             `json:"armor_class,omitempty"`
	InitiativeBonus    int             `json:"initiative_bonus,omitempty"`
	Speed              int             `json:"speed,omitempty"`
	HitPointMaximum    int             `json:"hit_point_maximum,omitempty"`
	HitPoints          int             `json:"hit_points,omitempty"`
	TemporaryHitPoints int             `json:"temporary_hit_points,omitempty"`
	HitDice            string          `json:"hit_dice,omitempty"`
	DeathSaveSuccesses int             `json:"death_save_successes,omitempty"`
	DeathSaveFailures  int             `json:"death_save_failures,omitempty"`
	Attacks            []SheetEntry    `json:"attacks,omitempty"`
	Spells             []SheetEntry    `json:"spells,omitempty"`
	SpellSlots         map[string]int  `json:"spell_slots,omitempty"`
	Equipment          []SheetEntry    `json:"equipment,omitempty"`
	Features           []SheetEntry    `json:"features,omitempty"`
	Proficiencies      []SheetEntry    `json:"proficiencies,omitempty"`
	Resources          []SheetEntry    `json:"resources,omitempty"`
	Currency           map[string]int  `json:"currency,omitempty"`
	Notes              string          `json:"notes,omitempty"`
}
type SheetModifiers struct {
	Proficiency int            `json:"proficiency"`
	Abilities   map[string]int `json:"abilities"`
	Saves       map[string]int `json:"saves"`
	Skills      map[string]int `json:"skills"`
}

var dicePattern = regexp.MustCompile(`^[0-9]{1,2}d(4|6|8|10|12|20|100)([+-][0-9]{1,3})?$`)

func (d SheetData) Validate() error {
	if d.Version != 1 || strings.TrimSpace(d.Name) == "" || len(d.Name) > 120 || d.Level < 1 || d.Level > 20 || d.Experience < 0 || d.Experience > 100000000 {
		return ErrInvalidSheet
	}
	for _, value := range []string{d.Species, d.Background, d.Classes, d.Alignment, d.HitDice, d.Notes} {
		if len(value) > 10000 {
			return ErrInvalidSheet
		}
	}
	if len(d.Abilities) != 6 {
		return fmt.Errorf("%w: six abilities required", ErrInvalidSheet)
	}
	for _, a := range abilities {
		if d.Abilities[a] < 1 || d.Abilities[a] > 30 {
			return fmt.Errorf("%w: %s score", ErrInvalidSheet, a)
		}
	}
	for a := range d.SaveProficiencies {
		if !hasAbility(a) {
			return ErrInvalidSheet
		}
	}
	for skill, rank := range d.SkillProficiencies {
		if _, ok := skillAbility[skill]; !ok || rank < 0 || rank > 2 {
			return ErrInvalidSheet
		}
	}
	for _, n := range []int{d.ArmorClass, d.Speed, d.HitPointMaximum, d.HitPoints, d.TemporaryHitPoints} {
		if n < 0 || n > 10000 {
			return ErrInvalidSheet
		}
	}
	if d.InitiativeBonus < -100 || d.InitiativeBonus > 100 || d.DeathSaveSuccesses < 0 || d.DeathSaveSuccesses > 3 || d.DeathSaveFailures < 0 || d.DeathSaveFailures > 3 {
		return ErrInvalidSheet
	}
	for _, list := range [][]SheetEntry{d.Attacks, d.Spells, d.Equipment, d.Features, d.Proficiencies, d.Resources} {
		if len(list) > 200 {
			return ErrInvalidSheet
		}
		for _, entry := range list {
			if strings.TrimSpace(entry.Name) == "" || len(entry.Name) > 120 || len(entry.Detail) > 10000 || len(entry.Dice) > 32 || entry.Modifier < -100 || entry.Modifier > 100 {
				return ErrInvalidSheet
			}
			if entry.Dice != "" && !dicePattern.MatchString(entry.Dice) {
				return ErrInvalidSheet
			}
		}
	}
	if len(d.SpellSlots) > 10 || len(d.Currency) > 20 {
		return ErrInvalidSheet
	}
	for k, v := range d.SpellSlots {
		if len(k) > 20 || v < 0 || v > 100 {
			return ErrInvalidSheet
		}
	}
	for k, v := range d.Currency {
		if len(k) > 20 || v < 0 || v > 100000000 {
			return ErrInvalidSheet
		}
	}
	return nil
}

// CheckDiceLimits applies the board limits to new and changed entry formulas.
// Each list keeps up to its previous count of each formula outside the limits.
func (d SheetData) CheckDiceLimits(previous *SheetData) error {
	for _, name := range rollLists {
		allowed := map[string]int{}
		if previous != nil {
			for _, e := range previous.list(name) {
				if _, err := room.ParseExpression(e.Dice); e.Dice != "" && err != nil {
					allowed[e.Dice]++
				}
			}
		}
		for _, e := range d.list(name) {
			if e.Dice == "" {
				continue
			}
			if _, err := room.ParseExpression(e.Dice); err != nil {
				if allowed[e.Dice] == 0 {
					return fmt.Errorf("%w: %s dice %q: %v", ErrInvalidSheet, e.Name, e.Dice, err)
				}
				allowed[e.Dice]--
			}
		}
	}
	return nil
}
func hasAbility(name string) bool {
	for _, a := range abilities {
		if a == name {
			return true
		}
	}
	return false
}

func (d SheetData) Modifiers() SheetModifiers {
	p := 2 + (d.Level-1)/4
	m := SheetModifiers{Proficiency: p, Abilities: map[string]int{}, Saves: map[string]int{}, Skills: map[string]int{}}
	for _, a := range abilities {
		mod := (d.Abilities[a] - 10) / 2
		if d.Abilities[a] < 10 && (d.Abilities[a]-10)%2 != 0 {
			mod--
		}
		m.Abilities[a] = mod
		m.Saves[a] = mod
		if d.SaveProficiencies[a] {
			m.Saves[a] += p
		}
	}
	for skill, a := range skillAbility {
		m.Skills[skill] = m.Abilities[a] + p*d.SkillProficiencies[skill]
	}
	return m
}
