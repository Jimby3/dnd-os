package room

import (
	"encoding/json"
	"testing"
	"time"
)

func TestPointerColorStableAndReserved(t *testing.T) {
	if pointerColor("player", "account-1") != pointerColor("player", "account-1") {
		t.Fatal("player color changed")
	}
	if pointerColor("dm", "account-1") != dmPointerColor {
		t.Fatal("DM color is not reserved")
	}
	for _, color := range pointerColors {
		if color == dmPointerColor {
			t.Fatal("player palette contains DM color")
		}
	}
}

func TestPointerRateLimit(t *testing.T) {
	last := time.Unix(100, 0)
	if !pointerRateLimited(last, last.Add(39*time.Millisecond)) {
		t.Fatal("accepted update inside 40 ms")
	}
	if pointerRateLimited(last, last.Add(40*time.Millisecond)) {
		t.Fatal("dropped update at 40 ms")
	}
	if pointerRateLimited(time.Time{}, last) {
		t.Fatal("dropped first update")
	}
}

func TestDecodePointerBoundsAndMap(t *testing.T) {
	mapData := &Map{Width: 100, Height: 80}
	for _, payload := range []string{`{"x":-1,"y":1}`, `{"x":1,"y":81}`, `{"x":NaN,"y":1}`} {
		if _, err := decodePointer(Message{Payload: json.RawMessage(payload)}, mapData, "1", "a", "A", Player); err == nil {
			t.Fatalf("accepted invalid pointer %s", payload)
		}
	}
	if _, err := decodePointer(Message{Payload: json.RawMessage(`{"x":1,"y":1}`)}, nil, "1", "a", "A", Player); err == nil || err.Error() != "map is not set" {
		t.Fatalf("no-map error: %v", err)
	}
}
