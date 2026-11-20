package room

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/coder/websocket"
)

// Task 392: a client that stops reading must be closed and removed, not left open and silent.
func TestStalledReaderIsDisconnected(t *testing.T) {
	writeTimeout = 200 * time.Millisecond
	defer func() { writeTimeout = 10 * time.Second }()
	r := New("campaign", Empty(), &memoryStore{})
	go r.Run(context.Background())
	served := make(chan struct{})
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, req *http.Request) {
		conn, err := websocket.Accept(w, req, nil)
		if err != nil {
			return
		}
		conn.SetReadLimit(-1)
		ServeClient(req.Context(), conn, Player, "player", "Player", func(c *Client) (*Room, bool, string) { return r, r.Join(c), "" })
		close(served)
	}))
	defer ts.Close()
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	conn, _, err := websocket.Dial(ctx, "ws"+strings.TrimPrefix(ts.URL, "http"), nil)
	if err != nil {
		t.Fatal(err)
	}
	conn.SetReadLimit(-1)
	if _, _, err := conn.Read(ctx); err != nil {
		t.Fatal(err)
	}
	// The test client now stops reading. 16 MB frames fill the socket buffers, so the server write blocks.
	big := strings.Repeat("x", 16<<20)
	for range 8 {
		r.Notify(big)
	}
	select {
	case <-served:
	case <-ctx.Done():
		t.Fatal("server kept a stalled client open")
	}
	for {
		if _, _, err := conn.Read(ctx); err != nil {
			if ctx.Err() != nil {
				t.Fatal("client socket was not closed")
			}
			return
		}
	}
}
