package main

import (
	"bufio"
	"context"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"log"
	"net"
	"net/http"
	"os"
	"os/signal"
	"strings"
	"sync"
	"syscall"
	"time"

	"dnd-os/backend/room"
	"golang.org/x/term"
)

type app struct {
	store    *Store
	hub      *room.Hub
	failures *failureLimiter
}
type failureLimiter struct {
	mu      sync.Mutex
	entries map[string][]time.Time
}

func newFailureLimiter() *failureLimiter { return &failureLimiter{entries: map[string][]time.Time{}} }
func (l *failureLimiter) blocked(ip string, now time.Time) bool {
	l.mu.Lock()
	defer l.mu.Unlock()
	recent := l.entries[ip][:0]
	for _, t := range l.entries[ip] {
		if now.Sub(t) < 15*time.Minute {
			recent = append(recent, t)
		}
	}
	l.entries[ip] = recent
	return len(recent) >= 10
}
func (l *failureLimiter) failed(ip string, now time.Time) {
	l.mu.Lock()
	defer l.mu.Unlock()
	l.entries[ip] = append(l.entries[ip], now)
	for k, v := range l.entries { // prune keys whose last failure has expired
		if now.Sub(v[len(v)-1]) >= 15*time.Minute {
			delete(l.entries, k)
		}
	}
}

type statusWriter struct {
	http.ResponseWriter
	status int
}

func (w *statusWriter) WriteHeader(code int) {
	w.status = code
	w.ResponseWriter.WriteHeader(code)
}
func (w *statusWriter) Hijack() (net.Conn, *bufio.ReadWriter, error) {
	return w.ResponseWriter.(http.Hijacker).Hijack()
}
func (w *statusWriter) Unwrap() http.ResponseWriter { return w.ResponseWriter }

func logRequests(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		start := time.Now()
		sw := &statusWriter{ResponseWriter: w, status: 200}
		next.ServeHTTP(sw, r)
		if r.URL.Path != "/healthz" {
			log.Printf("%s %s %d %s", r.Method, r.URL.Path, sw.status, time.Since(start).Round(time.Millisecond))
		}
	})
}

func main() {
	if len(os.Args) > 1 && (os.Args[1] == "create-owner" || os.Args[1] == "reset-password") {
		runCLI(os.Args[1:])
		return
	}
	store, err := NewStore(context.Background())
	if err != nil {
		log.Fatal(err)
	}
	defer store.Close()
	a := &app{store: store, hub: room.NewHub(store), failures: newFailureLimiter()}
	mux := http.NewServeMux()
	mux.HandleFunc("GET /healthz", func(w http.ResponseWriter, r *http.Request) {
		if err := store.pool.Ping(r.Context()); err != nil {
			log.Printf("healthz: %v", err)
			http.Error(w, "database unavailable", http.StatusServiceUnavailable)
			return
		}
		_, _ = w.Write([]byte("ok"))
	})
	mux.HandleFunc("GET /ws", a.ws)
	mux.HandleFunc("POST /api/login", a.login)
	mux.HandleFunc("POST /api/logout", a.logout)
	mux.HandleFunc("GET /api/me", a.me)
	mux.HandleFunc("GET /api/characters", a.sheets)
	mux.HandleFunc("POST /api/characters", a.sheets)
	mux.HandleFunc("POST /api/characters/import/preview", a.previewSheetPDF)
	mux.HandleFunc("GET /api/characters/{id}", a.sheet)
	mux.HandleFunc("PUT /api/characters/{id}", a.updateSheet)
	mux.HandleFunc("POST /api/characters/{id}/assign", a.assignSheet)
	mux.HandleFunc("POST /api/characters/{id}/archive", a.archiveSheet)
	mux.HandleFunc("POST /api/characters/{id}/restore", a.restoreSheet)
	mux.HandleFunc("GET /api/characters/{id}/rolls", a.sheetRolls)
	mux.HandleFunc("POST /api/characters/{id}/rolls", a.rollSheet)
	mux.HandleFunc("GET /api/campaigns", a.campaigns)
	mux.HandleFunc("POST /api/campaigns", a.createCampaign)
	mux.HandleFunc("GET /api/campaigns/{id}", a.campaign)
	mux.HandleFunc("GET /api/campaigns/{id}/permissions", a.getPermissions)
	mux.HandleFunc("PUT /api/campaigns/{id}/permissions", a.putPermissions)
	mux.HandleFunc("POST /api/campaigns/{id}/invites", a.createInvite)
	mux.HandleFunc("PATCH /api/campaigns/{id}/members/{account}", a.setMemberRole)
	mux.HandleFunc("DELETE /api/campaigns/{id}/members/{account}", a.removeMember)
	mux.HandleFunc("GET /api/campaigns/{id}/assets", a.assets)
	mux.HandleFunc("POST /api/campaigns/{id}/assets", a.assets)
	mux.HandleFunc("GET /api/campaigns/{id}/scenes", a.scenes)
	mux.HandleFunc("POST /api/campaigns/{id}/scenes", a.scenes)
	mux.HandleFunc("PATCH /api/campaigns/{id}/scenes/{scene}", a.scene)
	mux.HandleFunc("DELETE /api/campaigns/{id}/scenes/{scene}", a.scene)
	mux.HandleFunc("POST /api/campaigns/{id}/scenes/{scene}/switch", a.scene)
	mux.HandleFunc("GET /api/campaigns/{id}/quests", a.quests)
	mux.HandleFunc("POST /api/campaigns/{id}/quests", a.quests)
	mux.HandleFunc("PATCH /api/campaigns/{id}/quests/{quest}", a.quest)
	mux.HandleFunc("DELETE /api/campaigns/{id}/quests/{quest}", a.quest)
	mux.HandleFunc("PUT /api/campaigns/{id}/quests/order", a.questOrder)
	mux.HandleFunc("POST /api/campaigns/{id}/quests/{quest}/objectives", a.objectives)
	mux.HandleFunc("PATCH /api/campaigns/{id}/quests/{quest}/objectives/{objective}", a.objective)
	mux.HandleFunc("DELETE /api/campaigns/{id}/quests/{quest}/objectives/{objective}", a.objective)
	mux.HandleFunc("PUT /api/campaigns/{id}/quests/{quest}/objectives/order", a.objectiveOrder)
	mux.HandleFunc("GET /api/campaigns/{id}/game-sessions", a.gameSessions)
	mux.HandleFunc("POST /api/campaigns/{id}/game-sessions", a.gameSessions)
	mux.HandleFunc("PATCH /api/campaigns/{id}/game-sessions/{session}", a.gameSession)
	mux.HandleFunc("DELETE /api/campaigns/{id}/game-sessions/{session}", a.gameSession)
	mux.HandleFunc("PUT /api/campaigns/{id}/game-sessions/{session}/rsvp", a.gameSessionRSVP)
	mux.HandleFunc("DELETE /api/campaigns/{id}/game-sessions/{session}/rsvp", a.gameSessionRSVP)
	mux.HandleFunc("GET /api/assets/{asset}/image", a.assetImage)
	mux.HandleFunc("PUT /api/assets/{asset}/favorite", a.assetFavorite)
	mux.HandleFunc("DELETE /api/assets/{asset}/favorite", a.assetFavorite)
	mux.HandleFunc("DELETE /api/assets/{asset}", a.deleteAsset)
	mux.HandleFunc("PATCH /api/assets/{asset}", a.renameAsset)
	mux.HandleFunc("GET /api/invites/{token}", a.inviteInfo)
	mux.HandleFunc("POST /api/invites/{token}/register", a.registerInvite)
	mux.HandleFunc("POST /api/invites/{token}/join", a.joinInvite)
	srv := &http.Server{Addr: ":8080", Handler: logRequests(mux), ReadHeaderTimeout: 10 * time.Second}
	stop := make(chan os.Signal, 1)
	signal.Notify(stop, syscall.SIGTERM, os.Interrupt)
	go func() {
		<-stop
		ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		_ = srv.Shutdown(ctx)
	}()
	if err := srv.ListenAndServe(); !errors.Is(err, http.ErrServerClosed) {
		log.Fatal(err)
	}
	a.hub.Shutdown()
}
func (a *app) sceneDM(w http.ResponseWriter, r *http.Request) (Account, bool) {
	u, ok := a.account(w, r)
	if !ok {
		return Account{}, false
	}
	role, err := a.store.CampaignRole(r.Context(), r.PathValue("id"), u.ID)
	if err != nil || role != string(RoleDM) {
		writeJSON(w, 403, map[string]string{"error": "DM membership required"})
		return Account{}, false
	}
	return u, true
}
func sceneStatus(err error) int {
	switch {
	case errors.Is(err, ErrSceneName):
		return http.StatusBadRequest
	case errors.Is(err, ErrSceneNotFound):
		return http.StatusNotFound
	case errors.Is(err, ErrSceneExists), errors.Is(err, ErrSceneActive):
		return http.StatusConflict
	default:
		return http.StatusInternalServerError
	}
}
func (a *app) scenes(w http.ResponseWriter, r *http.Request) {
	if _, ok := a.sceneDM(w, r); !ok {
		return
	}
	campaignID := r.PathValue("id")
	if r.Method == http.MethodGet {
		items, err := a.store.ListScenes(r.Context(), campaignID)
		if err != nil {
			writeJSON(w, 500, map[string]string{"error": "could not list scenes"})
			return
		}
		var active any
		for _, item := range items {
			if item.Active {
				active = item.ID
			}
		}
		writeJSON(w, 200, map[string]any{"scenes": items, "active_scene_id": active})
		return
	}
	var in struct {
		Name string `json:"name"`
	}
	if decode(r, &in) != nil {
		writeJSON(w, 400, map[string]string{"error": "invalid request"})
		return
	}
	var value any
	err := a.hub.Do(r.Context(), campaignID, func(rm *room.Room) (err error) {
		value, err = rm.Scene(r.Context(), "create", "", in.Name)
		return err
	})
	if err != nil {
		status := sceneStatus(err)
		message := err.Error()
		if status == http.StatusInternalServerError {
			log.Printf("create scene: %v", err)
			message = "could not create scene"
		}
		writeJSON(w, status, map[string]string{"error": message})
		return
	}
	a.hub.Notify(campaignID, "scenes.changed")
	writeJSON(w, 201, value)
}
func (a *app) scene(w http.ResponseWriter, r *http.Request) {
	if _, ok := a.sceneDM(w, r); !ok {
		return
	}
	campaignID, id := r.PathValue("id"), r.PathValue("scene")
	switch r.Method {
	case http.MethodPatch:
		var in struct {
			Name string `json:"name"`
		}
		if decode(r, &in) != nil {
			writeJSON(w, 400, map[string]string{"error": "invalid request"})
			return
		}
		if err := a.store.RenameScene(r.Context(), campaignID, id, in.Name); err != nil {
			writeJSON(w, sceneStatus(err), map[string]string{"error": err.Error()})
			return
		}
		a.hub.Notify(campaignID, "scenes.changed")
		writeJSON(w, 200, map[string]bool{"ok": true})
	case http.MethodDelete:
		if err := a.store.DeleteScene(r.Context(), campaignID, id); err != nil {
			writeJSON(w, sceneStatus(err), map[string]string{"error": err.Error()})
			return
		}
		a.hub.Notify(campaignID, "scenes.changed")
		writeJSON(w, 200, map[string]bool{"ok": true})
	case http.MethodPost:
		err := a.hub.Do(r.Context(), campaignID, func(rm *room.Room) error {
			_, err := rm.Scene(r.Context(), "switch", id, "")
			return err
		})
		if err != nil {
			writeJSON(w, sceneStatus(err), map[string]string{"error": err.Error()})
			return
		}
		a.hub.Notify(campaignID, "scenes.changed")
		writeJSON(w, 200, map[string]bool{"ok": true})
	default:
		writeJSON(w, 405, map[string]string{"error": "method not allowed"})
	}
}
func (a *app) getPermissions(w http.ResponseWriter, r *http.Request) {
	u, ok := a.account(w, r)
	if !ok {
		return
	}
	role, err := a.store.CampaignRole(r.Context(), r.PathValue("id"), u.ID)
	if err != nil {
		writeJSON(w, 403, map[string]string{"error": "campaign membership required"})
		return
	}
	perms, err := a.store.LoadPerms(r.Context(), r.PathValue("id"))
	if err != nil {
		writeJSON(w, 500, map[string]string{"error": "could not load permissions"})
		return
	}
	if role != string(RoleDM) {
		writeJSON(w, 200, map[string]any{"effective": perms.Effective(u.ID)})
		return
	}
	capabilities := []string{room.CapTokenMove, room.CapDiceRoll, room.CapCombat, room.CapMapMeasure, room.CapMapPointer, room.CapQuestStatus, room.CapDrawing}
	writeJSON(w, 200, map[string]any{"defaults": perms.Defaults, "overrides": perms.Overrides, "capabilities": capabilities})
}
func (a *app) putPermissions(w http.ResponseWriter, r *http.Request) {
	u, ok := a.account(w, r)
	if !ok {
		return
	}
	var perms room.Perms
	if decode(r, &perms) != nil || perms.Validate() != nil {
		writeJSON(w, 400, map[string]string{"error": "invalid permissions"})
		return
	}
	if err := a.store.SavePerms(r.Context(), r.PathValue("id"), u.ID, perms); err != nil {
		if errors.Is(err, ErrForbidden) {
			writeJSON(w, 403, map[string]string{"error": "DM membership required"})
		} else if errors.Is(err, ErrInvalidPermissionOverride) {
			writeJSON(w, 400, map[string]string{"error": err.Error()})
		} else {
			writeJSON(w, 500, map[string]string{"error": "could not save permissions"})
		}
		return
	}
	a.hub.SetPerms(r.PathValue("id"), perms)
	writeJSON(w, 200, perms)
}
func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(v)
}
func decode(r *http.Request, v any) error {
	r.Body = http.MaxBytesReader(nil, r.Body, 1<<20)
	defer r.Body.Close()
	return json.NewDecoder(r.Body).Decode(v)
}
func (a *app) account(w http.ResponseWriter, r *http.Request) (Account, bool) {
	h := strings.TrimPrefix(r.Header.Get("Authorization"), "Bearer ")
	u, err := a.store.SessionAccount(r.Context(), h)
	if err != nil {
		writeJSON(w, 401, map[string]string{"error": "login required"})
		return Account{}, false
	}
	return u, true
}
func (a *app) login(w http.ResponseWriter, r *http.Request) {
	var in struct {
		Email    string `json:"email"`
		Password string `json:"password"`
	}
	if decode(r, &in) != nil {
		writeJSON(w, 400, map[string]string{"error": "invalid request"})
		return
	}
	ip := r.Header.Get("X-Client-IP")
	if ip == "" {
		ip = "unknown"
	}
	now := time.Now()
	if a.failures.blocked(ip, now) {
		writeJSON(w, 429, map[string]string{"error": "too many failed login attempts"})
		return
	}
	u, err := a.store.CheckLogin(r.Context(), in.Email, in.Password)
	if err != nil {
		a.failures.failed(ip, now)
		writeJSON(w, 401, map[string]string{"error": "invalid email or password"})
		return
	}
	session, err := a.store.CreateSession(r.Context(), u.ID)
	if err != nil {
		writeJSON(w, 500, map[string]string{"error": "could not create session"})
		return
	}
	writeJSON(w, 200, map[string]string{"token": session})
}
func (a *app) logout(w http.ResponseWriter, r *http.Request) {
	h := strings.TrimPrefix(r.Header.Get("Authorization"), "Bearer ")
	if err := a.store.DeleteSession(r.Context(), h); err != nil {
		writeJSON(w, 500, map[string]string{"error": "could not end session"})
		return
	}
	writeJSON(w, 200, map[string]bool{"ok": true})
}
func (a *app) me(w http.ResponseWriter, r *http.Request) {
	if u, ok := a.account(w, r); ok {
		writeJSON(w, 200, u)
	}
}
func (a *app) campaigns(w http.ResponseWriter, r *http.Request) {
	u, ok := a.account(w, r)
	if !ok {
		return
	}
	items, err := a.store.ListMyCampaigns(r.Context(), u.ID)
	if err != nil {
		writeJSON(w, 500, map[string]string{"error": "could not list campaigns"})
		return
	}
	writeJSON(w, 200, items)
}
func (a *app) createCampaign(w http.ResponseWriter, r *http.Request) {
	u, ok := a.account(w, r)
	if !ok {
		return
	}
	var in struct {
		Name string `json:"name"`
	}
	if decode(r, &in) != nil {
		writeJSON(w, 400, map[string]string{"error": "invalid request"})
		return
	}
	campaign, err := a.store.CreateOwnedCampaign(r.Context(), u.ID, in.Name)
	switch {
	case errors.Is(err, ErrInvalidName):
		writeJSON(w, 400, map[string]string{"error": "Campaign name must be 1 to 80 characters."})
	case errors.Is(err, ErrCampaignLimit):
		writeJSON(w, 409, map[string]string{"error": "You own 10 campaigns, which is the limit."})
	case err != nil:
		writeJSON(w, 500, map[string]string{"error": "could not create campaign"})
	default:
		writeJSON(w, 201, campaign)
	}
}
func (a *app) campaign(w http.ResponseWriter, r *http.Request) {
	u, ok := a.account(w, r)
	if !ok {
		return
	}
	members, err := a.store.CampaignMembers(r.Context(), r.PathValue("id"), u.ID)
	if errors.Is(err, ErrForbidden) {
		writeJSON(w, 403, map[string]string{"error": "campaign membership required"})
		return
	}
	if err != nil {
		writeJSON(w, 500, map[string]string{"error": "could not load campaign"})
		return
	}
	var campaign Campaign
	if err = a.store.pool.QueryRow(r.Context(), `SELECT id,name,owner_account_id,created_at FROM campaigns WHERE id=$1`, r.PathValue("id")).Scan(&campaign.ID, &campaign.Name, &campaign.OwnerAccountID, &campaign.CreatedAt); err != nil {
		writeJSON(w, 404, map[string]string{"error": "campaign not found"})
		return
	}
	atTable := map[string]bool{}
	for _, id := range a.hub.Online(campaign.ID) {
		atTable[id] = true
	}
	for i := range members {
		members[i].Online = atTable[members[i].AccountID]
		if u.ID != campaign.OwnerAccountID {
			members[i].Email = "" // only the owner sees member emails
		}
	}
	writeJSON(w, 200, map[string]any{"campaign": campaign, "members": members})
}
func (a *app) createInvite(w http.ResponseWriter, r *http.Request) {
	u, ok := a.account(w, r)
	if !ok {
		return
	}
	var in struct {
		Role MembershipRole `json:"role"`
	}
	if decode(r, &in) != nil {
		writeJSON(w, 400, map[string]string{"error": "invalid request"})
		return
	}
	value, err := a.store.CreateInvite(r.Context(), r.PathValue("id"), u.ID, in.Role)
	if errors.Is(err, ErrForbidden) {
		writeJSON(w, 403, map[string]string{"error": "only the owner can create invites"})
		return
	}
	if err != nil {
		writeJSON(w, 400, map[string]string{"error": "could not create invite"})
		return
	}
	writeJSON(w, 201, map[string]string{"token": value})
}
func (a *app) inviteInfo(w http.ResponseWriter, r *http.Request) {
	info, err := a.store.InviteInfo(r.Context(), r.PathValue("token"))
	if err != nil {
		writeJSON(w, 404, map[string]string{"error": "invite is invalid or used"})
		return
	}
	writeJSON(w, 200, info)
}
func (a *app) registerInvite(w http.ResponseWriter, r *http.Request) {
	var in struct {
		Email    string `json:"email"`
		Name     string `json:"name"`
		Password string `json:"password"`
	}
	if decode(r, &in) != nil {
		writeJSON(w, 400, map[string]string{"error": "invalid request"})
		return
	}
	u, err := a.store.AcceptInviteNewAccount(r.Context(), r.PathValue("token"), in.Email, in.Name, in.Password)
	if err != nil {
		writeStoreError(w, err)
		return
	}
	session, err := a.store.CreateSession(r.Context(), u.ID)
	if err != nil {
		writeJSON(w, 500, map[string]string{"error": "could not create session"})
		return
	}
	writeJSON(w, 201, map[string]any{"token": session, "user": u})
}
func (a *app) joinInvite(w http.ResponseWriter, r *http.Request) {
	var in struct {
		Email    string `json:"email"`
		Password string `json:"password"`
	}
	if decode(r, &in) != nil {
		writeJSON(w, 400, map[string]string{"error": "invalid request"})
		return
	}
	ip := r.Header.Get("X-Client-IP")
	if ip == "" {
		ip = "unknown"
	}
	now := time.Now()
	if a.failures.blocked(ip, now) {
		writeJSON(w, 429, map[string]string{"error": "too many failed login attempts"})
		return
	}
	u, err := a.store.CheckLogin(r.Context(), in.Email, in.Password)
	if err != nil {
		a.failures.failed(ip, now)
		writeJSON(w, 401, map[string]string{"error": "invalid email or password"})
		return
	}
	if err = a.store.AcceptInviteExisting(r.Context(), r.PathValue("token"), u.ID); err != nil {
		writeStoreError(w, err)
		return
	}
	session, err := a.store.CreateSession(r.Context(), u.ID)
	if err != nil {
		writeJSON(w, 500, map[string]string{"error": "could not create session"})
		return
	}
	writeJSON(w, 200, map[string]any{"token": session, "user": u})
}
func writeStoreError(w http.ResponseWriter, err error) {
	switch {
	case errors.Is(err, ErrNotFound):
		writeJSON(w, 404, map[string]string{"error": "invite is invalid or used"})
	case errors.Is(err, ErrAlreadyMember):
		writeJSON(w, 409, map[string]string{"error": "already a campaign member"})
	case errors.Is(err, ErrUnauthorized):
		writeJSON(w, 401, map[string]string{"error": "invalid email or password"})
	default:
		writeJSON(w, 400, map[string]string{"error": "request rejected"})
	}
}
func runCLI(args []string) {
	ctx := context.Background()
	store, err := NewStore(ctx)
	if err != nil {
		log.Fatal(err)
	}
	defer store.Close()
	switch args[0] {
	case "create-owner":
		f := flag.NewFlagSet("create-owner", flag.ExitOnError)
		email := f.String("email", "", "owner email")
		name := f.String("name", "", "owner display name")
		campaign := f.String("campaign", "", "first campaign name")
		_ = f.Parse(args[1:])
		password := readPassword()
		u, c, err := store.CreateOwner(ctx, *email, *name, password, *campaign)
		if err != nil {
			log.Fatal(err)
		}
		fmt.Printf("Created owner %s (%s) and campaign %s (%s)\n", u.DisplayName, u.Email, c.Name, c.ID)
	case "reset-password":
		f := flag.NewFlagSet("reset-password", flag.ExitOnError)
		email := f.String("email", "", "account email")
		_ = f.Parse(args[1:])
		password := readPassword()
		if err = store.ResetPassword(ctx, *email, password); err != nil {
			log.Fatal(err)
		}
		fmt.Printf("Password reset for %s\n", *email)
	}
}
func readPassword() string {
	if term.IsTerminal(int(os.Stdin.Fd())) {
		fmt.Fprint(os.Stderr, "Password: ")
		password, err := term.ReadPassword(int(os.Stdin.Fd()))
		fmt.Fprintln(os.Stderr)
		if err != nil {
			log.Fatal("read password")
		}
		return string(password)
	}
	line, err := bufio.NewReader(os.Stdin).ReadString('\n')
	if err != nil && len(line) == 0 {
		log.Fatal("read password from stdin")
	}
	return strings.TrimRight(line, "\r\n")
}
