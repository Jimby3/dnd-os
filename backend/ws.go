package main

import (
	"context"
	"log"
	"net/http"
	"os"
	"strings"
	"time"

	"dnd-os/backend/room"
	"github.com/coder/websocket"
)

func (a *app) ws(w http.ResponseWriter, r *http.Request) {
	wsHandler(a.store.SessionAccount, a.store.CampaignRole, a.store.TouchMember, a.hub)(w, r)
}

func wsHandler(session func(context.Context, string) (Account, error), campaignRole func(context.Context, string, string) (string, error), touch func(context.Context, string, string) error, hub *room.Hub) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		campaignID := r.URL.Query().Get("campaign")
		if campaignID == "" {
			http.Error(w, "campaign required", http.StatusBadRequest)
			return
		}
		cookie, err := r.Cookie("session")
		if err != nil {
			http.Error(w, "login required", http.StatusUnauthorized)
			return
		}
		account, err := session(r.Context(), cookie.Value)
		if err != nil {
			http.Error(w, "login required", http.StatusUnauthorized)
			return
		}
		generation := hub.Generation(campaignID, account.ID)
		role, err := campaignRole(r.Context(), campaignID, account.ID)
		if err != nil {
			http.Error(w, "campaign membership required", http.StatusForbidden)
			return
		}
		origins := strings.FieldsFunc(os.Getenv("WS_ORIGINS"), func(r rune) bool { return r == ',' || r == ' ' })
		conn, err := websocket.Accept(w, r, &websocket.AcceptOptions{OriginPatterns: origins})
		if err != nil {
			return
		}
		defer conn.CloseNow()
		wsRole := room.Role(role)
		if wsRole != room.DM && wsRole != room.Player {
			conn.Close(websocket.StatusPolicyViolation, "invalid campaign role")
			return
		}
		if _, err := hub.Get(r.Context(), campaignID); err != nil {
			conn.Close(websocket.StatusInternalError, "room load failed")
			return
		}
		lastSeen := func() {
			ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
			defer cancel()
			if err := touch(ctx, campaignID, account.ID); err != nil {
				log.Printf("last_seen_at: %v", err) // never block the socket on this
			}
		}
		lastSeen()
		defer lastSeen()
		room.ServeClient(r.Context(), conn, wsRole, account.ID, account.DisplayName, func(c *room.Client) (*room.Room, bool, string) {
			return hub.JoinLive(r.Context(), campaignID, account.ID, generation, c)
		})
	}
}
