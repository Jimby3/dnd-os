package room

import (
	"context"
	"encoding/json"
	"testing"
)

// A revoked client is dropped with its reason. Its queued messages, such as a chat history request, are ignored.
// A revoke that drops no one leaves the room running.
func TestRevokeDropsAccountAndIgnoresItsQueuedMessages(t *testing.T) {
	r := NewWithRolls("campaign", Empty(), nil, Perms{Defaults: map[string]bool{CapChat: true}}, &chatMemoryStore{})
	go r.Run(context.Background())
	stay := &Client{Role: DM, Account: "dm", Send: make(chan []byte, 8), Done: make(chan struct{})}
	gone := &Client{Role: Player, Account: "p", Send: make(chan []byte, 8), Done: make(chan struct{})}
	for _, c := range []*Client{stay, gone} {
		if !r.Join(c) {
			t.Fatal("join failed")
		}
		recv(t, c)
	}
	r.Revoke("nobody", "removed")
	r.Revoke("p", "removed")
	<-gone.Done
	if gone.CloseReason != "removed" {
		t.Fatalf("close reason %q", gone.CloseReason)
	}
	// gone.Send is closed: a reply to this request would panic the room.
	r.Submit(gone, Message{Type: "chat.history", Payload: json.RawMessage(`{}`)})
	if online := r.Online(); len(online) != 1 || online[0] != "dm" {
		t.Fatalf("online %v", online)
	}
	// An empty room stays up after a revoke of an absent account.
	empty := NewWithRolls("empty", Empty(), nil, Perms{}, nil)
	go empty.Run(context.Background())
	empty.Revoke("nobody", "role")
	if !empty.Join(&Client{Role: DM, Account: "dm", Send: make(chan []byte, 8), Done: make(chan struct{})}) {
		t.Fatal("empty room stopped after a revoke that dropped no one")
	}
}
