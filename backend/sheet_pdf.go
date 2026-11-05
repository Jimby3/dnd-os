package main

import (
	"bytes"
	"fmt"
	"io"
	"net/http"
	"regexp"
	"sort"
	"strconv"
	"strings"

	"rsc.io/pdf"
)

type PDFPreview struct {
	Data     SheetData `json:"data"`
	Warnings []string  `json:"warnings"`
	Mapped   int       `json:"mapped"`
	Unmapped int       `json:"unmapped"`
}

var pdfNumber = regexp.MustCompile(`-?[0-9]+`)
var pdfSpell = regexp.MustCompile(`(?i)^spell[ _-]*name[ _-]*[0-9]+`)
var pdfAttack = regexp.MustCompile(`(?i)^attack[ _-]*name[ _-]*[0-9]+`)
var pdfEquipment = regexp.MustCompile(`(?i)^(eq|attuned) name[0-9]+`)
var pdfWeapon = regexp.MustCompile(`(?i)^wpn name( [0-9]+)?$`)
var pdfDice = regexp.MustCompile(`[0-9]{1,2}d(?:4|6|8|10|12|20|100)(?:[+-][0-9]{1,3})?`)

func pdfWidgetValues(content []byte) (fields map[string]string, err error) {
	defer func() {
		if recover() != nil {
			fields = nil
			err = ErrInvalidSheet
		}
	}()
	if len(content) < 8 || !bytes.HasPrefix(content, []byte("%PDF-")) {
		return nil, ErrInvalidSheet
	}
	r, err := pdf.NewReader(bytes.NewReader(content), int64(len(content)))
	if err != nil || r.NumPage() < 1 || r.NumPage() > 12 {
		return nil, ErrInvalidSheet
	}
	fields = map[string]string{}
	widgets := 0
	for p := 1; p <= r.NumPage(); p++ {
		annots := r.Page(p).V.Key("Annots")
		if annots.Len() > 2000 {
			return nil, ErrInvalidSheet
		}
		for i := 0; i < annots.Len(); i++ {
			w := annots.Index(i)
			if w.Key("Subtype").Name() != "Widget" {
				continue
			}
			widgets++
			if widgets > 3000 {
				return nil, ErrInvalidSheet
			}
			name := w.Key("T").Text()
			value := w.Key("V").Text()
			if value == "" {
				value = w.Key("V").Name()
			}
			if name != "" && value != "" && value != "Off" {
				fields[name] = value
			}
		}
	}
	if widgets == 0 || len(fields) == 0 {
		return nil, ErrInvalidSheet
	}
	return fields, nil
}
func parsePDFSheet(content []byte) (PDFPreview, error) {
	fields, err := pdfWidgetValues(content)
	if err != nil {
		return PDFPreview{}, err
	}
	d := SheetData{Version: 1, Level: 1, Abilities: map[string]int{}}
	for _, a := range abilities {
		d.Abilities[a] = 10
	}
	mapped := 0
	usedNames := map[string]bool{}
	seenAbilities := map[string]bool{}
	for name, value := range fields {
		key := strings.ToLower(strings.Map(func(r rune) rune {
			if r == ' ' || r == '_' || r == '-' {
				return -1
			}
			return r
		}, name))
		value = strings.TrimSpace(value)
		n, _ := strconv.Atoi(pdfNumber.FindString(value))
		used := true
		switch key {
		case "charactername", "name":
			d.Name = value
		case "classlevel", "class", "classes":
			d.Classes = value
			if key == "classlevel" {
				level := 0
				for _, part := range pdfNumber.FindAllString(value, -1) {
					n, _ := strconv.Atoi(part)
					if n >= 1 && n <= 20 {
						level += n
					}
				}
				if level > 0 {
					d.Level = level
				}
			}
		case "level":
			d.Level = n
		case "race", "species":
			d.Species = value
		case "background":
			d.Background = value
		case "alignment":
			d.Alignment = value
		case "experiencepoints", "xp":
			d.Experience = n
		case "armorclass", "ac":
			d.ArmorClass = n
		case "init", "initiative":
			d.InitiativeBonus = n
		case "speed":
			d.Speed = n
		case "hpmax", "maxhp", "hitpointmaximum":
			d.HitPointMaximum = n
		case "hpcurrent", "currenthp", "hitpoints":
			d.HitPoints = n
		case "hptemp", "temphp", "temporaryhitpoints":
			d.TemporaryHitPoints = n
		case "hitdice", "total":
			d.HitDice = value
		case "cp", "sp", "ep", "gp", "pp":
			if d.Currency == nil {
				d.Currency = map[string]int{}
			}
			d.Currency[key] = n
		case "proficiencieslang":
			d.Proficiencies = append(d.Proficiencies, SheetEntry{Name: "Languages and proficiencies", Detail: value})
		case "age", "gender", "height", "weight", "eyes", "hair", "skin", "faith", "size",
			"alliesorganizations", "defenses", "savemodifiers", "actions1", "actions2",
			"additionalsenses", "weightcarried", "encumbered", "pushdraglift":
			d.Notes += name + ": " + value + "\n"
		case "personalitytraits", "ideals", "bonds", "flaws", "backstory", "notes":
			d.Notes += name + ": " + value + "\n"
		default:
			used = false
			for _, a := range abilities {
				short := a[:3]
				if key == a || key == short || key == a+"score" || key == short+"score" {
					d.Abilities[a] = n
					seenAbilities[a] = true
					used = true
					break
				}
			}
			for _, a := range abilities {
				if key == a[:3]+"prof" {
					if d.SaveProficiencies == nil {
						d.SaveProficiencies = map[string]bool{}
					}
					d.SaveProficiencies[a] = value != ""
					used = true
				}
			}
			if strings.HasSuffix(key, "prof") {
				skill := strings.TrimSuffix(key, "prof")
				if skill == "animal" {
					skill = "animal_handling"
				}
				if skill == "sleightofhand" {
					skill = "sleight_of_hand"
				}
				if _, ok := skillAbility[skill]; ok {
					if d.SkillProficiencies == nil {
						d.SkillProficiencies = map[string]int{}
					}
					rank := 1
					if strings.EqualFold(value, "E") {
						rank = 2
					}
					d.SkillProficiencies[skill] = rank
					used = true
				}
			}
			if strings.HasPrefix(key, "featurestraits") {
				d.Features = append(d.Features, SheetEntry{Name: name, Detail: value})
				used = true
			}
			if pdfSpell.MatchString(name) {
				used = true
			}
			if pdfAttack.MatchString(name) {
				d.Attacks = append(d.Attacks, SheetEntry{Name: value})
				used = true
			}
			if pdfEquipment.MatchString(name) {
				d.Equipment = append(d.Equipment, SheetEntry{Name: value})
				used = true
			}
			if pdfWeapon.MatchString(name) {
				d.Attacks = append(d.Attacks, SheetEntry{Name: value})
				used = true
			}
		}
		if used {
			mapped++
			usedNames[name] = true
		}
	}
	spellKeys := []string{}
	for key := range fields {
		if pdfSpell.MatchString(key) {
			spellKeys = append(spellKeys, key)
		}
	}
	sort.Slice(spellKeys, func(i, j int) bool { return pdfIndex(spellKeys[i]) < pdfIndex(spellKeys[j]) })
	header := ""
	for _, key := range spellKeys {
		index := pdfIndex(key)
		if v := fields[fmt.Sprintf("spellHeader%d", index)]; v != "" {
			header = v
			usedNames[fmt.Sprintf("spellHeader%d", index)] = true
			mapped++
		}
		detail := []string{}
		if header != "" {
			detail = append(detail, "Section: "+header)
		}
		for _, prefix := range []string{"spellSource", "spellSaveHit", "spellCastingTime", "spellRange", "spellComponents", "spellDuration", "spellPage", "spellNotes", "spellPrepared"} {
			field := fmt.Sprintf("%s%d", prefix, index)
			if v := strings.TrimSpace(fields[field]); v != "" {
				detail = append(detail, prefix+": "+v)
				if !usedNames[field] {
					mapped++
					usedNames[field] = true
				}
			}
		}
		d.Spells = append(d.Spells, SheetEntry{Name: fields[key], Detail: strings.Join(detail, "; ")})
	}
	for key, value := range fields {
		if !strings.HasPrefix(key, "spellSlotHeader") {
			continue
		}
		index := pdfIndex(key)
		h := fields[fmt.Sprintf("spellHeader%d", index)]
		level := pdfNumber.FindString(h)
		count := pdfNumber.FindString(value)
		if level == "" || count == "" {
			continue
		}
		n, _ := strconv.Atoi(count)
		if d.SpellSlots == nil {
			d.SpellSlots = map[string]int{}
		}
		d.SpellSlots["level"+level] = n
		if !usedNames[key] {
			mapped++
			usedNames[key] = true
		}
	}
	for i := range d.Equipment {
		for key, value := range fields {
			if !pdfEquipment.MatchString(key) || value != d.Equipment[i].Name {
				continue
			}
			suffix := key[strings.Index(key, "Name")+4:]
			detail := []string{}
			prefixes := []string{"Eq Qty", "Eq Weight"}
			if strings.HasPrefix(key, "Attuned") {
				prefixes = []string{"Attuned Qty", "Attuned Weight"}
			}
			for _, prefix := range prefixes {
				field := prefix + suffix
				if v := strings.TrimSpace(fields[field]); v != "" {
					detail = append(detail, prefix+": "+v)
					if !usedNames[field] {
						mapped++
						usedNames[field] = true
					}
				}
			}
			d.Equipment[i].Detail = strings.Join(detail, "; ")
			break
		}
	}
	for i := range d.Attacks {
		for key, value := range fields {
			if !pdfWeapon.MatchString(key) || value != d.Attacks[i].Name {
				continue
			}
			suffix := "1"
			if strings.HasSuffix(key, " 2") {
				suffix = "2"
			} else if strings.HasSuffix(key, " 3") {
				suffix = "3"
			}
			for _, prefix := range []string{"Wpn" + suffix + " AtkBonus", "Wpn" + suffix + " Damage", "Wpn Notes " + suffix} {
				for field, v := range fields {
					if strings.TrimSpace(field) != prefix || v == "" {
						continue
					}
					d.Attacks[i].Detail += prefix + ": " + v + "; "
					if prefix == "Wpn"+suffix+" Damage" {
						if dice := pdfDice.FindString(v); dice != "" {
							d.Attacks[i].Dice = dice
						}
					}
					if !usedNames[field] {
						mapped++
						usedNames[field] = true
					}
				}
			}
			break
		}
	}
	warnings := []string{}
	if d.Name == "" {
		warnings = append(warnings, "Character name is missing. Enter it before confirmation.")
	}
	for _, a := range abilities {
		if !seenAbilities[a] {
			warnings = append(warnings, fmt.Sprintf("Check %s score. Missing scores default to 10.", a))
		}
	}
	unmapped := len(fields) - mapped
	if unmapped > 0 {
		warnings = append(warnings, fmt.Sprintf("%d PDF fields were not mapped. Review the sheet before confirmation.", unmapped))
	}
	return PDFPreview{Data: d, Warnings: warnings, Mapped: mapped, Unmapped: unmapped}, nil
}
func pdfIndex(key string) int {
	value := pdfNumber.FindString(key)
	n, _ := strconv.Atoi(value)
	return n
}
func (a *app) previewSheetPDF(w http.ResponseWriter, r *http.Request) {
	if _, ok := a.account(w, r); !ok {
		return
	}
	r.Body = http.MaxBytesReader(w, r.Body, 10<<20)
	if err := r.ParseMultipartForm(10 << 20); err != nil {
		sheetError(w, ErrInvalidSheet)
		return
	}
	defer r.MultipartForm.RemoveAll()
	f, _, err := r.FormFile("file")
	if err != nil {
		sheetError(w, ErrInvalidSheet)
		return
	}
	defer f.Close()
	content, err := io.ReadAll(io.LimitReader(f, 10<<20))
	if err != nil || len(content) >= 10<<20 {
		sheetError(w, ErrInvalidSheet)
		return
	}
	preview, err := parsePDFSheet(content)
	if err != nil {
		sheetError(w, err)
		return
	}
	writeJSON(w, 200, preview)
}
