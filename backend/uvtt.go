package main

import (
	"encoding/base64"
	"encoding/json"
	"errors"
	"math"
	"net/http"
)

// maxImportWalls matches the room wall cap.
const maxImportWalls = 2000

type uvttPoint struct{ X, Y float64 }

// parseUVTT reads a Universal VTT file (.dd2vtt, .uvtt). It returns the map image, its grid size in pixels,
// and wall segments [x1,y1,x2,y2] in image pixels. Portals load as plain walls.
func parseUVTT(data []byte) ([]byte, string, int, [][4]float64, error) {
	var f struct {
		Resolution *struct {
			Origin  uvttPoint `json:"map_origin"`
			PerGrid float64   `json:"pixels_per_grid"`
		} `json:"resolution"`
		LineOfSight [][]uvttPoint `json:"line_of_sight"`
		Objects     [][]uvttPoint `json:"objects_line_of_sight"`
		Portals     []struct {
			Bounds []uvttPoint `json:"bounds"`
		} `json:"portals"`
		Image string `json:"image"`
	}
	if err := json.Unmarshal(data, &f); err != nil {
		return nil, "", 0, nil, errors.New("map file is not valid Universal VTT JSON")
	}
	if f.Resolution == nil || !(f.Resolution.PerGrid > 0) || f.Resolution.PerGrid > 1000 {
		return nil, "", 0, nil, errors.New("map file has no valid resolution")
	}
	img, err := base64.StdEncoding.DecodeString(f.Image)
	if err != nil || len(img) == 0 {
		return nil, "", 0, nil, errors.New("map file has no valid image")
	}
	mime := http.DetectContentType(img)
	if mime != "image/png" && mime != "image/jpeg" && mime != "image/webp" {
		return nil, "", 0, nil, errors.New("map file image must be PNG, JPEG, or WebP")
	}
	lines := append(f.LineOfSight, f.Objects...)
	for _, p := range f.Portals {
		lines = append(lines, p.Bounds)
	}
	r := f.Resolution
	px := func(v, o float64) float64 { return math.Round((v-o)*r.PerGrid*100) / 100 }
	walls := [][4]float64{}
	for _, line := range lines {
		for i := 1; i < len(line); i++ {
			w := [4]float64{px(line[i-1].X, r.Origin.X), px(line[i-1].Y, r.Origin.Y), px(line[i].X, r.Origin.X), px(line[i].Y, r.Origin.Y)}
			if w[0] == w[2] && w[1] == w[3] {
				continue
			}
			for _, v := range w {
				if math.IsNaN(v) || math.IsInf(v, 0) {
					return nil, "", 0, nil, errors.New("map file has an invalid wall")
				}
			}
			if len(walls) == maxImportWalls {
				return nil, "", 0, nil, errors.New("map file has more than 2000 walls")
			}
			walls = append(walls, w)
		}
	}
	return img, mime, int(math.Round(r.PerGrid)), walls, nil
}
