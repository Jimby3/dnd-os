package room

import (
	"encoding/json"
	"errors"
	"math"
)

// MaxLinePoints is the most points a line measurement may have.
const MaxLinePoints = 8

type Measurement struct {
	ID     string       `json:"id"`
	Owner  string       `json:"owner"`
	Kind   string       `json:"kind"`
	Points [][2]float64 `json:"points"`
	Feet   float64      `json:"feet"`
	Radius float64      `json:"radius,omitempty"`
}

func CalculateMeasurement(m Map, kind, id, owner string, points [][2]float64) (Measurement, error) {
	if m.Grid <= 0 || m.FeetPerGrid <= 0 || m.Width <= 0 || m.Height <= 0 {
		return Measurement{}, errors.New("map scale is invalid")
	}
	if kind != "line" && kind != "range" {
		return Measurement{}, errors.New("invalid measurement kind")
	}
	// A line has a start, up to six waypoints, and an end. A range has a centre and an edge point.
	if len(points) < 2 || len(points) > MaxLinePoints || (kind == "range" && len(points) != 2) || id == "" || owner == "" {
		return Measurement{}, errors.New("invalid measurement")
	}
	for _, p := range points {
		if math.IsNaN(p[0]) || math.IsNaN(p[1]) || math.IsInf(p[0], 0) || math.IsInf(p[1], 0) || p[0] < 0 || p[1] < 0 || p[0] > m.Width || p[1] > m.Height {
			return Measurement{}, errors.New("measurement point is outside map bounds")
		}
	}
	result := Measurement{ID: id, Owner: owner, Kind: kind, Points: points}
	if kind == "range" {
		result.Radius = math.Hypot(points[1][0]-points[0][0], points[1][1]-points[0][1])
		result.Feet = result.Radius / m.Grid * m.FeetPerGrid
		return result, nil
	}
	// Clamp to full cells, like place(). A point in a partial edge cell snaps to the nearest full cell.
	cell := func(v, offset, bound float64) int {
		last := math.Max(0, math.Floor((bound-offset-m.Grid)/m.Grid))
		return int(math.Max(0, math.Min(math.Floor((v-offset)/m.Grid), last)))
	}
	cells := make([][2]int, len(points))
	result.Points = make([][2]float64, len(points))
	for i, p := range points {
		cells[i] = [2]int{cell(p[0], m.GridOffsetX, m.Width), cell(p[1], m.GridOffsetY, m.Height)}
		result.Points[i] = [2]float64{m.GridOffsetX + (float64(cells[i][0])+.5)*m.Grid, m.GridOffsetY + (float64(cells[i][1])+.5)*m.Grid}
		if q := result.Points[i]; q[0] < 0 || q[1] < 0 || q[0] > m.Width || q[1] > m.Height {
			return Measurement{}, errors.New("snapped measurement point is outside map bounds")
		}
	}
	// Each segment counts on its own. Feet is the sum of the segments.
	squares := 0
	for i := 1; i < len(cells); i++ {
		dx, dy := int(math.Abs(float64(cells[i][0]-cells[i-1][0]))), int(math.Abs(float64(cells[i][1]-cells[i-1][1])))
		diagonal, straight := min(dx, dy), max(dx, dy)-min(dx, dy)
		squares += straight + diagonal + diagonal/2
	}
	result.Feet = float64(squares) * m.FeetPerGrid
	return result, nil
}

func decodeMeasurement(msg Message, owner string, mapData *Map, id string) (Measurement, error) {
	if mapData == nil {
		return Measurement{}, errors.New("map is not set")
	}
	var p struct {
		Kind   string       `json:"kind"`
		Points [][2]float64 `json:"points"`
	}
	if json.Unmarshal(msg.Payload, &p) != nil {
		return Measurement{}, errors.New("invalid measurement")
	}
	return CalculateMeasurement(*mapData, p.Kind, id, owner, p.Points)
}
