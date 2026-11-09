package main

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"sync"
	"testing"
	"time"

	"dnd-os/backend/room"
	"github.com/coder/websocket"
)

func TestQuestAPIAndStore(t *testing.T) {
	if os.Getenv("PGHOST") == "" {
		t.Skip("set PGHOST and related PG* variables to a migrated test database")
	}
	ctx := context.Background()
	store, err := NewStore(ctx)
	if err != nil {
		t.Fatal(err)
	}
	defer store.Close()
	suffix := fmt.Sprint(time.Now().UnixNano())
	dm, campaign, err := store.CreateOwner(ctx, "quest-dm-"+suffix+"@example.invalid", "DM", "password123", "Quests")
	if err != nil {
		t.Fatal(err)
	}
	player, err := store.CreateAccount(ctx, "quest-player-"+suffix+"@example.invalid", "Player")
	if err != nil {
		t.Fatal(err)
	}
	if err = store.AddMembership(ctx, campaign.ID, player.ID, RolePlayer); err != nil {
		t.Fatal(err)
	}
	outsider, err := store.CreateAccount(ctx, "quest-outsider-"+suffix+"@example.invalid", "Outsider")
	if err != nil {
		t.Fatal(err)
	}
	_, otherCampaign, err := store.CreateOwner(ctx, "quest-other-"+suffix+"@example.invalid", "Other DM", "password123", "Other")
	if err != nil {
		t.Fatal(err)
	}
	dmToken, err := store.CreateSession(ctx, dm.ID)
	if err != nil {
		t.Fatal(err)
	}
	playerToken, err := store.CreateSession(ctx, player.ID)
	if err != nil {
		t.Fatal(err)
	}
	a := &app{store: store, hub: room.NewHub(store)}
	questMux := http.NewServeMux()
	questMux.HandleFunc("GET /ws", a.ws)
	questMux.HandleFunc("POST /api/campaigns/{id}/quests", a.quests)
	questServer := httptest.NewServer(questMux)
	defer questServer.Close()
	wsURL := "ws" + strings.TrimPrefix(questServer.URL, "http") + "/ws?campaign=" + campaign.ID
	wsCtx, wsCancel := context.WithTimeout(ctx, 5*time.Second)
	defer wsCancel()
	conn, _, err := websocket.Dial(wsCtx, wsURL, &websocket.DialOptions{HTTPHeader: http.Header{"Cookie": []string{"session=" + dmToken}}})
	if err != nil {
		t.Fatal(err)
	}
	defer conn.Close(websocket.StatusNormalClosure, "")
	if _, _, err = conn.Read(wsCtx); err != nil {
		t.Fatal(err)
	}
	post, err := http.NewRequest(http.MethodPost, questServer.URL+"/api/campaigns/"+campaign.ID+"/quests", strings.NewReader(`{"title":"Notify connected clients"}`))
	if err != nil {
		t.Fatal(err)
	}
	post.Header.Set("Authorization", "Bearer "+dmToken)
	post.Header.Set("Content-Type", "application/json")
	posted, err := http.DefaultClient.Do(post)
	if err != nil {
		t.Fatal(err)
	}
	posted.Body.Close()
	if posted.StatusCode != http.StatusCreated {
		t.Fatalf("quest REST write=%d", posted.StatusCode)
	}
	_, event, err := conn.Read(wsCtx)
	if err != nil || string(event) != `{"type":"quests.changed"}` {
		t.Fatalf("quest notification=%s err=%v", event, err)
	}
	if _, err = store.pool.Exec(ctx, `DELETE FROM quests WHERE campaign_id=$1 AND title='Notify connected clients'`, campaign.ID); err != nil {
		t.Fatal(err)
	}
	call := func(handler http.HandlerFunc, token, method, path, body string) *httptest.ResponseRecorder {
		req := httptest.NewRequest(method, path, strings.NewReader(body))
		req.Header.Set("Authorization", "Bearer "+token)
		req.SetPathValue("id", campaign.ID)
		rec := httptest.NewRecorder()
		handler(rec, req)
		return rec
	}
	dmCall := func(handler http.HandlerFunc, method, body string) *httptest.ResponseRecorder {
		return call(handler, dmToken, method, "/api/campaigns/"+campaign.ID+"/quests", body)
	}
	playerCall := func(handler http.HandlerFunc, method, body string) *httptest.ResponseRecorder {
		return call(handler, playerToken, method, "/api/campaigns/"+campaign.ID+"/quests", body)
	}
	create := dmCall(a.quests, http.MethodPost, `{"title":"Find the key","description":"In the ruins","hidden":false}`)
	if create.Code != 201 {
		t.Fatalf("create=%d %s", create.Code, create.Body)
	}
	var quest Quest
	if err = json.Unmarshal(create.Body.Bytes(), &quest); err != nil {
		t.Fatal(err)
	}
	second := dmCall(a.quests, http.MethodPost, `{"title":"Second quest"}`)
	var secondQuest Quest
	if second.Code != 201 || json.Unmarshal(second.Body.Bytes(), &secondQuest) != nil {
		t.Fatalf("second quest=%d %s", second.Code, second.Body)
	}
	var hiddenQuestID string
	if err = store.pool.QueryRow(ctx, `INSERT INTO quests(campaign_id,title,hidden) VALUES($1,'Hidden quest',true) RETURNING id::text`, campaign.ID).Scan(&hiddenQuestID); err != nil {
		t.Fatal(err)
	}
	if _, err = store.pool.Exec(ctx, `INSERT INTO quests(campaign_id,title,status) VALUES($1,'Bad status','unknown')`, campaign.ID); err == nil {
		t.Fatal("quest status check accepted an unknown value")
	}
	if _, err = store.pool.Exec(ctx, `INSERT INTO quests(campaign_id,title) VALUES($1,'   ')`, campaign.ID); err == nil {
		t.Fatal("quest title check accepted blank text")
	}
	objReq := httptest.NewRequest(http.MethodPost, "/", strings.NewReader(`{"text":"Search the cellar"}`))
	objReq.Header.Set("Authorization", "Bearer "+dmToken)
	objReq.SetPathValue("id", campaign.ID)
	objReq.SetPathValue("quest", quest.ID)
	objRec := httptest.NewRecorder()
	a.objectives(objRec, objReq)
	if objRec.Code != 201 {
		t.Fatalf("objective create=%d %s", objRec.Code, objRec.Body)
	}
	var objective QuestObjective
	if err = json.Unmarshal(objRec.Body.Bytes(), &objective); err != nil {
		t.Fatal(err)
	}
	hiddenReq := httptest.NewRequest(http.MethodPost, "/", strings.NewReader(`{"text":"Secret clue","hidden":true}`))
	hiddenReq.Header.Set("Authorization", "Bearer "+dmToken)
	hiddenReq.SetPathValue("id", campaign.ID)
	hiddenReq.SetPathValue("quest", quest.ID)
	hiddenRec := httptest.NewRecorder()
	a.objectives(hiddenRec, hiddenReq)
	if hiddenRec.Code != 201 {
		t.Fatalf("hidden objective create=%d", hiddenRec.Code)
	}
	if _, err = store.pool.Exec(ctx, `INSERT INTO quest_objectives(quest_id,text) VALUES($1,'   ')`, quest.ID); err == nil {
		t.Fatal("objective text check accepted blank text")
	}
	var hiddenObjective QuestObjective
	if err = json.Unmarshal(hiddenRec.Body.Bytes(), &hiddenObjective); err != nil {
		t.Fatal(err)
	}
	orderReq := httptest.NewRequest(http.MethodPut, "/", strings.NewReader(fmt.Sprintf(`{"ids":[%q,%q,%q]}`, secondQuest.ID, quest.ID, hiddenQuestID)))
	orderReq.Header.Set("Authorization", "Bearer "+dmToken)
	orderReq.SetPathValue("id", campaign.ID)
	orderRec := httptest.NewRecorder()
	a.questOrder(orderRec, orderReq)
	if orderRec.Code != 204 {
		t.Fatalf("quest reorder=%d %s", orderRec.Code, orderRec.Body)
	}
	objOrderReq := httptest.NewRequest(http.MethodPut, "/", strings.NewReader(fmt.Sprintf(`{"ids":[%q,%q]}`, hiddenObjective.ID, objective.ID)))
	objOrderReq.Header.Set("Authorization", "Bearer "+dmToken)
	objOrderReq.SetPathValue("id", campaign.ID)
	objOrderReq.SetPathValue("quest", quest.ID)
	objOrderRec := httptest.NewRecorder()
	a.objectiveOrder(objOrderRec, objOrderReq)
	if objOrderRec.Code != 204 {
		t.Fatalf("objective reorder=%d %s", objOrderRec.Code, objOrderRec.Body)
	}
	playerList := playerCall(a.quests, http.MethodGet, "")
	if playerList.Code != 200 || strings.Contains(playerList.Body.String(), "Secret clue") {
		t.Fatalf("player list leaked hidden content: %d %s", playerList.Code, playerList.Body)
	}
	if strings.Contains(playerList.Body.String(), "Hidden quest") {
		t.Fatalf("player list leaked hidden quest: %s", playerList.Body)
	}
	hiddenQuestPatch := httptest.NewRequest(http.MethodPatch, "/", strings.NewReader(`{"status":"completed"}`))
	hiddenQuestPatch.Header.Set("Authorization", "Bearer "+playerToken)
	hiddenQuestPatch.SetPathValue("id", campaign.ID)
	hiddenQuestPatch.SetPathValue("quest", hiddenQuestID)
	hiddenQuestResponse := httptest.NewRecorder()
	a.quest(hiddenQuestResponse, hiddenQuestPatch)
	if hiddenQuestResponse.Code != http.StatusNotFound {
		t.Fatalf("hidden quest update=%d", hiddenQuestResponse.Code)
	}
	if got := call(a.quests, "bad-session", http.MethodGet, "/api/campaigns/"+campaign.ID+"/quests", ""); got.Code != 401 {
		t.Fatalf("invalid session status=%d", got.Code)
	}
	outsiderToken, err := store.CreateSession(ctx, outsider.ID)
	if err != nil {
		t.Fatal(err)
	}
	if got := call(a.quests, outsiderToken, http.MethodGet, "/api/campaigns/"+campaign.ID+"/quests", ""); got.Code != 403 {
		t.Fatalf("non-member status=%d", got.Code)
	}
	questReq := func(token, body string) *httptest.ResponseRecorder {
		r := httptest.NewRequest(http.MethodPatch, "/", strings.NewReader(body))
		r.Header.Set("Authorization", "Bearer "+token)
		r.SetPathValue("id", campaign.ID)
		r.SetPathValue("quest", quest.ID)
		w := httptest.NewRecorder()
		a.quest(w, r)
		return w
	}
	if got := questReq(playerToken, `{"status":"completed"}`); got.Code != 200 {
		t.Fatalf("player status=%d %s", got.Code, got.Body)
	}
	if got := questReq(playerToken, `{"title":"Nope"}`); got.Code != 403 {
		t.Fatalf("player title status=%d", got.Code)
	}
	if got := questReq(playerToken, `{"status":"failed","title":"Nope"}`); got.Code != 403 {
		t.Fatalf("player mixed update status=%d", got.Code)
	}
	objPatch := func(token, body string) *httptest.ResponseRecorder {
		r := httptest.NewRequest(http.MethodPatch, "/", strings.NewReader(body))
		r.Header.Set("Authorization", "Bearer "+token)
		r.SetPathValue("id", campaign.ID)
		r.SetPathValue("quest", quest.ID)
		r.SetPathValue("objective", objective.ID)
		w := httptest.NewRecorder()
		a.objective(w, r)
		return w
	}
	if got := objPatch(playerToken, `{"done":true}`); got.Code != 200 {
		t.Fatalf("player objective tick=%d %s", got.Code, got.Body)
	}
	if got := objPatch(playerToken, `{"text":"Nope"}`); got.Code != 403 {
		t.Fatalf("player objective text status=%d", got.Code)
	}
	hiddenID := ""
	if err = store.pool.QueryRow(ctx, `SELECT id::text FROM quest_objectives WHERE quest_id=$1 AND hidden`, quest.ID).Scan(&hiddenID); err != nil {
		t.Fatal(err)
	}
	r := httptest.NewRequest(http.MethodPatch, "/", strings.NewReader(`{"done":true}`))
	r.Header.Set("Authorization", "Bearer "+playerToken)
	r.SetPathValue("id", campaign.ID)
	r.SetPathValue("quest", quest.ID)
	r.SetPathValue("objective", hiddenID)
	rw := httptest.NewRecorder()
	a.objective(rw, r)
	if rw.Code != 404 {
		t.Fatalf("hidden objective update=%d", rw.Code)
	}
	if err = store.SavePerms(ctx, campaign.ID, dm.ID, room.Perms{Defaults: map[string]bool{room.CapQuestStatus: false}}); err != nil {
		t.Fatal(err)
	}
	if got := questReq(playerToken, `{"status":"failed"}`); got.Code != 403 {
		t.Fatalf("denied capability status=%d", got.Code)
	}
	if got := objPatch(playerToken, `{"done":false}`); got.Code != 403 {
		t.Fatalf("denied objective capability status=%d", got.Code)
	}
	var wg sync.WaitGroup
	for _, body := range []string{`{"title":"Concurrent title"}`, `{"description":"Concurrent description"}`} {
		wg.Add(1)
		go func(body string) {
			defer wg.Done()
			req := httptest.NewRequest(http.MethodPatch, "/", strings.NewReader(body))
			req.Header.Set("Authorization", "Bearer "+dmToken)
			req.SetPathValue("id", campaign.ID)
			req.SetPathValue("quest", quest.ID)
			res := httptest.NewRecorder()
			a.quest(res, req)
			if res.Code != 200 {
				t.Errorf("concurrent update=%d %s", res.Code, res.Body)
			}
		}(body)
	}
	wg.Wait()
	var title, description string
	if err = store.pool.QueryRow(ctx, `SELECT title,description FROM quests WHERE id=$1`, quest.ID).Scan(&title, &description); err != nil || title != "Concurrent title" || description != "Concurrent description" {
		t.Fatalf("concurrent fields title=%q description=%q err=%v", title, description, err)
	}
	var otherQuest string
	if err = store.pool.QueryRow(ctx, `INSERT INTO quests(campaign_id,title) VALUES($1,'Other quest') RETURNING id::text`, otherCampaign.ID).Scan(&otherQuest); err != nil {
		t.Fatal(err)
	}
	r = httptest.NewRequest(http.MethodPatch, "/", strings.NewReader(`{"title":"cross campaign"}`))
	r.Header.Set("Authorization", "Bearer "+dmToken)
	r.SetPathValue("id", campaign.ID)
	r.SetPathValue("quest", otherQuest)
	rw = httptest.NewRecorder()
	a.quest(rw, r)
	if rw.Code != 404 {
		t.Fatalf("cross-campaign update=%d", rw.Code)
	}
	if _, err = store.pool.Exec(ctx, `INSERT INTO quest_objectives(quest_id,text) VALUES($1,'cascade')`, quest.ID); err != nil {
		t.Fatal(err)
	}
	if _, err = store.pool.Exec(ctx, `DELETE FROM quests WHERE id=$1`, quest.ID); err != nil {
		t.Fatal(err)
	}
	var remaining int
	if err = store.pool.QueryRow(ctx, `SELECT count(*) FROM quest_objectives WHERE quest_id=$1`, quest.ID).Scan(&remaining); err != nil || remaining != 0 {
		t.Fatalf("objective cascade count=%d err=%v", remaining, err)
	}
	if _, err = store.pool.Exec(ctx, `DELETE FROM campaigns WHERE id=$1`, otherCampaign.ID); err != nil {
		t.Fatal(err)
	}
	if err = store.pool.QueryRow(ctx, `SELECT count(*) FROM quests WHERE campaign_id=$1`, otherCampaign.ID).Scan(&remaining); err != nil || remaining != 0 {
		t.Fatalf("campaign quest cascade count=%d err=%v", remaining, err)
	}
}
