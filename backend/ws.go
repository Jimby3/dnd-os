package main

import (
	"context"
	"net/http"
	"os"
	"strings"

	"dnd-os/backend/room"
	"github.com/coder/websocket"
)

func (a *app) ws(w http.ResponseWriter, r *http.Request) {
	wsHandler(a.store.SessionAccount, a.store.CampaignRole, a.hub)(w, r)
}

func wsHandler(session func(context.Context, string) (Account, error), campaignRole func(context.Context, string, string) (string, error), hub *room.Hub) http.HandlerFunc {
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
		live, err := hub.Get(r.Context(), campaignID)
		if err != nil {
			conn.Close(websocket.StatusInternalError, "room load failed")
			return
		}
		room.ServeClient(r.Context(), conn, live, wsRole, account.ID, account.DisplayName)
	}
}
