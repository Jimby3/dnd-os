package room

import (
	"context"
	"encoding/json"
	"time"

	"github.com/coder/websocket"
)

// CloseRevoked is the close code for a socket the server ended: reason "removed" or "role".
const CloseRevoked websocket.StatusCode = 4001

// writeTimeout bounds one frame write. A client that reads slower is closed.
var writeTimeout = 10 * time.Second

func ServeClient(ctx context.Context, conn *websocket.Conn, role Role, account, displayName string, join func(*Client) (*Room, bool, string)) {
	clientCtx, cancel := context.WithCancel(ctx)
	defer cancel()
	c := &Client{Role: role, Account: account, DisplayName: displayName, Send: make(chan []byte, 32), Done: make(chan struct{})}
	r, ok, reason := join(c)
	if !ok {
		if reason != "" {
			conn.Close(CloseRevoked, reason)
		} else {
			conn.Close(websocket.StatusInternalError, "room closed")
		}
		return
	}
	defer func() { r.Leave(c); conn.Close(websocket.StatusNormalClosure, "") }()
	go func() {
		select {
		case <-c.Done:
			if c.CloseReason != "" { // the room wrote it before it closed Done. Close before cancel: a cancelled Read drops the connection without a close frame.
				conn.Close(CloseRevoked, c.CloseReason)
			}
			cancel()
		case <-clientCtx.Done():
		}
	}()
	go func() {
		for {
			select {
			case b, ok := <-c.Send:
				if !ok {
					return
				}
				writeCtx, writeCancel := context.WithTimeout(clientCtx, writeTimeout)
				err := conn.Write(writeCtx, websocket.MessageText, b)
				writeCancel()
				if err != nil {
					return
				}
			case <-clientCtx.Done():
				return
			}
		}
	}()
	for {
		_, b, err := conn.Read(clientCtx)
		if err != nil {
			return
		}
		var m Message
		if json.Unmarshal(b, &m) != nil || m.Type == "" {
			_ = conn.Write(ctx, websocket.MessageText, []byte(`{"type":"error","error":"invalid message"}`))
			continue
		}
		if !r.Submit(c, m) {
			return
		}
	}
}
