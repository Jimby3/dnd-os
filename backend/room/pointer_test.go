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

func TestPointerPing(t *testing.T) {
	r, clients := startTestRoom(t, 2)
	dm, player := clients[0], clients[1]
	r.Submit(dm, Message{Type: "map.set", Payload: json.RawMessage(`{"url":"map","width":100,"height":80,"grid":10}`)})
	expectMessage(t, dm, "event")
	expectMessage(t, player, "event")
	before := r.state.Rev
	r.Submit(player, Message{Type: "pointer.ping", Payload: json.RawMessage(`{"x":20,"y":30}`)})
	for _, c := range clients {
		ping := expectMessage(t, c, "pointer.ping")
		if ping["name"] != player.DisplayName || ping["account"] != player.Account || ping["x"] != 20.0 || ping["y"] != 30.0 || ping["focus"] != false {
			t.Fatalf("bad ping: %#v", ping)
		}
	}
	if r.state.Rev != before {
		t.Fatal("ping changed room revision")
	}
	r.Submit(player, Message{Type: "pointer.ping", Payload: json.RawMessage(`{"x":20,"y":30,"focus":true}`)})
	if got := expectMessage(t, player, "error")["error"]; got != "only the DM may focus players" {
		t.Fatalf("focus error %v", got)
	}
	r.Submit(player, Message{Type: "pointer.ping", Payload: json.RawMessage(`{"x":200,"y":30}`)})
	if got := expectMessage(t, player, "error")["error"]; got != "pointer is outside map bounds" {
		t.Fatalf("bounds error %v", got)
	}
	r.Submit(dm, Message{Type: "pointer.ping", Payload: json.RawMessage(`{"x":5,"y":5,"focus":true}`)})
	if ping := expectMessage(t, player, "pointer.ping"); ping["focus"] != true {
		t.Fatalf("focus ping %#v", ping)
	}
	expectMessage(t, dm, "pointer.ping")
	r.SetPerms(Perms{Defaults: map[string]bool{CapMapPointer: false}, Overrides: map[string]map[string]bool{}})
	expectMessage(t, player, "perms")
	r.Submit(player, Message{Type: "pointer.ping", Payload: json.RawMessage(`{"x":20,"y":30}`)})
	if got := expectMessage(t, player, "error")["error"]; got != "permission denied: map.pointer" {
		t.Fatalf("permission error %v", got)
	}
}
