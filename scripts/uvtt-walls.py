#!/usr/bin/env python3
"""Print the SQL that stores the walls of a Universal VTT file on a builtin map (task 382).

Usage: python3 -I scripts/uvtt-walls.py FILE.dd2vtt PIXELS_PER_CELL IMAGE_PATH
The walls match backend/uvtt.go parseUVTT, scaled to the WebP size of the builtin map.
With no arguments, it runs its self-check.
"""
import json
import sys


def walls(data, px):
    origin = data["resolution"]["map_origin"]
    lines = (data.get("line_of_sight") or []) + (data.get("objects_line_of_sight") or [])
    lines += [p["bounds"] for p in data.get("portals") or []]
    out = []
    for line in lines:
        for a, b in zip(line, line[1:]):
            w = [round((p[k] - origin[k]) * px, 2) for p in (a, b) for k in ("x", "y")]
            if w[:2] != w[2:]:
                out.append([int(v) if v == int(v) else v for v in w])
    assert len(out) <= 2000, "more than 2000 walls"
    return out


def main():
    if len(sys.argv) == 1:
        sample = {"resolution": {"map_origin": {"x": 1, "y": 0}}, "line_of_sight": [[{"x": 1, "y": 0}, {"x": 3, "y": 0}, {"x": 3, "y": 0}]],
                  "portals": [{"bounds": [{"x": 4, "y": 0.5}, {"x": 4, "y": 1.25}]}]}
        assert walls(sample, 10) == [[0, 0, 20, 0], [30, 5, 30, 12.5]], walls(sample, 10)
        print("ok")
        return
    path, px, image = sys.argv[1], float(sys.argv[2]), sys.argv[3]
    with open(path) as f:
        found = walls(json.load(f), px)
    if found:
        text = json.dumps(found, separators=(",", ":"))
        print(f"UPDATE assets SET walls='{text}'::jsonb WHERE visibility='builtin' AND image_path='{image}';")


main()
