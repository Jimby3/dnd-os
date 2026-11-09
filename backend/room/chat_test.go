package room

import (
	"encoding/json"
	"strings"
	"testing"
)

func TestValidateChat(t *testing.T) {
	if text, err := ValidateChat("  hello  ", nil, "a"); err != nil || text != "hello" {
		t.Fatalf("trim: %q %v", text, err)
	}
	for _, text := range []string{"  ", strings.Repeat("x", 1001)} {
		if _, err := ValidateChat(text, nil, "a"); err == nil {
			t.Fatalf("accepted text length %d", len(text))
		}
	}
	if _, err := ValidateChat("ok", []string{"b", "b"}, "a"); err == nil {
		t.Fatal("accepted duplicate recipient")
	}
	if _, err := ValidateChat("ok", []string{"a"}, "a"); err == nil {
		t.Fatal("accepted sender as recipient")
	}
	if _, err := ValidateChat("ok", []string{""}, "a"); err == nil {
		t.Fatal("accepted empty recipient")
	}
	tooMany := make([]string, 21)
	for i := range tooMany {
		tooMany[i] = string(rune('b' + i))
	}
	if _, err := ValidateChat("ok", tooMany, "a"); err == nil {
		t.Fatal("accepted more than 20 recipients")
	}
}

func TestDecodeChatRejectsMalformedPayload(t *testing.T) {
	if _, _, err := DecodeChatSend(Message{Payload: json.RawMessage(`not-json`)}, "a"); err == nil {
		t.Fatal("accepted malformed payload")
	}
}

func TestCanReadChat(t *testing.T) {
	m := ChatMessage{SenderAccountID: "a", To: []string{"b"}}
	if !canRead(m, "a") || !canRead(m, "b") || canRead(m, "c") {
		t.Fatal("private message visibility is wrong")
	}
	m.To = nil
	if !canRead(m, "c") {
		t.Fatal("group message was not visible")
	}
}
