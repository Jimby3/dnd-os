package room

import (
	"encoding/json"
	"errors"
	"hash/fnv"
	"math"
)

type Pointer struct {
	ID      string  `json:"id"`
	Account string  `json:"account"`
	Name    string  `json:"name"`
	Role    string  `json:"role"`
	Color   string  `json:"color"`
	X       float64 `json:"x"`
	Y       float64 `json:"y"`
}

const dmPointerColor = "#f5a524"

var pointerColors = []string{"#30a46c", "#3e63dd", "#8e4ec6", "#e5484d", "#00a2c7"}

func pointerColor(role, account string) string {
	if role == "dm" {
		return dmPointerColor
	}
	h := fnv.New32a()
	_, _ = h.Write([]byte(account))
	return pointerColors[h.Sum32()%uint32(len(pointerColors))]
}

type pointerPing struct {
	X     float64 `json:"x"`
	Y     float64 `json:"y"`
	Focus bool    `json:"focus"`
}

func decodePing(msg Message, mapData *Map, role Role) (pointerPing, error) {
	var p pointerPing
	if json.Unmarshal(msg.Payload, &p) != nil {
		return p, errors.New("invalid ping")
	}
	if p.Focus && role != DM {
		return p, errors.New("only the DM may focus players")
	}
	_, err := decodePointer(msg, mapData, "", "", "", role)
	return p, err
}

func decodePointer(msg Message, mapData *Map, id, account, name string, role Role) (Pointer, error) {
	if mapData == nil {
		return Pointer{}, errors.New("map is not set")
	}
	var p struct {
		X float64 `json:"x"`
		Y float64 `json:"y"`
	}
	if json.Unmarshal(msg.Payload, &p) != nil {
		return Pointer{}, errors.New("invalid pointer")
	}
	if math.IsNaN(p.X) || math.IsNaN(p.Y) || math.IsInf(p.X, 0) || math.IsInf(p.Y, 0) || p.X < 0 || p.Y < 0 || p.X > mapData.Width || p.Y > mapData.Height {
		return Pointer{}, errors.New("pointer is outside map bounds")
	}
	roleName := "player"
	if role == "dm" {
		roleName = "dm"
	}
	return Pointer{ID: id, Account: account, Name: name, Role: roleName, Color: pointerColor(roleName, account), X: p.X, Y: p.Y}, nil
}
