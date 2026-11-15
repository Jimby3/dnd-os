package main

import (
	"encoding/base64"
	"fmt"
	"reflect"
	"strings"
	"testing"
)

// png1 is the PNG signature, enough for the type sniff.
var png1 = base64.StdEncoding.EncodeToString([]byte("\x89PNG\r\n\x1a\n0000"))

func TestParseUVTT(t *testing.T) {
	file := `{"resolution":{"map_origin":{"x":1,"y":0},"map_size":{"x":4,"y":2},"pixels_per_grid":10},
		"line_of_sight":[[{"x":1,"y":0},{"x":3,"y":0},{"x":3,"y":2}],[{"x":2,"y":1},{"x":2,"y":1}]],
		"objects_line_of_sight":[],
		"portals":[{"bounds":[{"x":4,"y":0.5},{"x":4,"y":1.25}]}],
		"image":"` + png1 + `"}`
	img, mime, grid, walls, err := parseUVTT([]byte(file))
	if err != nil || mime != "image/png" || grid != 10 || len(img) != 12 {
		t.Fatalf("got %s %d %d %v", mime, grid, len(img), err)
	}
	want := [][4]float64{{0, 0, 20, 0}, {20, 0, 20, 20}, {30, 5, 30, 12.5}}
	if !reflect.DeepEqual(walls, want) {
		t.Fatalf("walls = %v", walls)
	}
	many := strings.Repeat(`{"x":0,"y":0},{"x":1,"y":0},`, 1000) + `{"x":0,"y":0},{"x":1,"y":0}`
	for name, bad := range map[string]string{
		"base64":     `{"resolution":{"pixels_per_grid":10},"image":"!!"}`,
		"resolution": `{"image":"` + png1 + `"}`,
		"too many":   fmt.Sprintf(`{"resolution":{"pixels_per_grid":10},"line_of_sight":[[%s]],"image":"%s"}`, many, png1),
		"json":       `{`,
	} {
		if _, _, _, _, err := parseUVTT([]byte(bad)); err == nil {
			t.Errorf("%s: no error", name)
		}
	}
}
