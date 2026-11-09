package main

import (
	"errors"
	"net/http"
	"strconv"
	"strings"

	"dnd-os/backend/room"
)

type QuestObjective struct {
	ID        string `json:"id"`
	Text      string `json:"text"`
	Done      bool   `json:"done"`
	Hidden    bool   `json:"hidden"`
	SortOrder int    `json:"sort_order"`
}
type Quest struct {
	ID          string           `json:"id"`
	CampaignID  string           `json:"campaign_id"`
	Title       string           `json:"title"`
	Description string           `json:"description"`
	Status      string           `json:"status"`
	Hidden      bool             `json:"hidden"`
	SortOrder   int              `json:"sort_order"`
	Objectives  []QuestObjective `json:"objectives"`
}

func (a *app) questAccess(w http.ResponseWriter, r *http.Request) (Account, string, bool) {
	u, ok := a.account(w, r)
	if !ok {
		return Account{}, "", false
	}
	role, err := a.store.CampaignRole(r.Context(), r.PathValue("id"), u.ID)
	if err != nil {
		writeJSON(w, 403, map[string]string{"error": "campaign membership required"})
		return u, "", false
	}
	return u, role, true
}
func (a *app) quests(w http.ResponseWriter, r *http.Request) {
	_, role, ok := a.questAccess(w, r)
	if !ok {
		return
	}
	campaign := r.PathValue("id")
	if r.Method == http.MethodGet {
		rows, err := a.store.pool.Query(r.Context(), `SELECT q.id::text,q.campaign_id::text,q.title,q.description,q.status,q.hidden,q.sort_order,o.id::text,o.text,o.done,o.hidden,o.sort_order FROM quests q LEFT JOIN quest_objectives o ON o.quest_id=q.id AND ($2 OR NOT o.hidden) WHERE q.campaign_id=$1 AND ($2 OR NOT q.hidden) ORDER BY q.sort_order,q.id,o.sort_order,o.id`, campaign, role == "dm")
		if err != nil {
			writeJSON(w, 500, map[string]string{"error": "could not list quests"})
			return
		}
		defer rows.Close()
		items := []Quest{}
		byID := map[string]int{}
		for rows.Next() {
			var q Quest
			var oid, text *string
			var done, hidden *bool
			var order *int
			if err = rows.Scan(&q.ID, &q.CampaignID, &q.Title, &q.Description, &q.Status, &q.Hidden, &q.SortOrder, &oid, &text, &done, &hidden, &order); err != nil {
				writeJSON(w, 500, map[string]string{"error": "could not list quests"})
				return
			}
			i, exists := byID[q.ID]
			if !exists {
				q.Objectives = []QuestObjective{}
				items = append(items, q)
				i = len(items) - 1
				byID[q.ID] = i
			}
			if oid != nil {
				items[i].Objectives = append(items[i].Objectives, QuestObjective{ID: *oid, Text: *text, Done: *done, Hidden: *hidden, SortOrder: *order})
			}
		}
		if rows.Err() != nil {
			writeJSON(w, 500, map[string]string{"error": "could not list quests"})
			return
		}
		writeJSON(w, 200, map[string]any{"quests": items})
		return
	}
	if role != "dm" {
		writeJSON(w, 403, map[string]string{"error": "DM membership required"})
		return
	}
	var in struct {
		Title       string `json:"title"`
		Description string `json:"description"`
		Status      string `json:"status"`
		Hidden      bool   `json:"hidden"`
		SortOrder   int    `json:"sort_order"`
	}
	if decode(r, &in) != nil || strings.TrimSpace(in.Title) == "" {
		writeJSON(w, 400, map[string]string{"error": "title is required"})
		return
	}
	var q Quest
	err := a.store.pool.QueryRow(r.Context(), `INSERT INTO quests(campaign_id,title,description,status,hidden,sort_order) VALUES($1,$2,$3,COALESCE(NULLIF($4,''),'active'),$5,$6) RETURNING id::text,campaign_id::text,title,description,status,hidden,sort_order`, campaign, strings.TrimSpace(in.Title), in.Description, in.Status, in.Hidden, in.SortOrder).Scan(&q.ID, &q.CampaignID, &q.Title, &q.Description, &q.Status, &q.Hidden, &q.SortOrder)
	if err != nil {
		writeJSON(w, 400, map[string]string{"error": "invalid quest"})
		return
	}
	q.Objectives = []QuestObjective{}
	a.hub.Notify(campaign, "quests.changed")
	writeJSON(w, 201, q)
}
func (a *app) quest(w http.ResponseWriter, r *http.Request) {
	u, role, ok := a.questAccess(w, r)
	if !ok {
		return
	}
	campaign, id := r.PathValue("id"), r.PathValue("quest")
	if r.Method == http.MethodDelete {
		if role != "dm" {
			writeJSON(w, 403, map[string]string{"error": "DM membership required"})
			return
		}
		tag, err := a.store.pool.Exec(r.Context(), `DELETE FROM quests WHERE id=$1 AND campaign_id=$2`, id, campaign)
		if err != nil {
			writeJSON(w, 404, map[string]string{"error": "quest not found"})
			return
		}
		if tag.RowsAffected() == 0 {
			writeJSON(w, 404, map[string]string{"error": "quest not found"})
			return
		}
		a.hub.Notify(campaign, "quests.changed")
		w.WriteHeader(204)
		return
	}
	var fields map[string]any
	if decode(r, &fields) != nil || len(fields) == 0 {
		writeJSON(w, 400, map[string]string{"error": "invalid quest fields"})
		return
	}
	if role != "dm" {
		if len(fields) != 1 {
			writeJSON(w, 403, map[string]string{"error": "players may only change status"})
			return
		}
		if _, ok := fields["status"]; !ok {
			writeJSON(w, 403, map[string]string{"error": "players may only change status"})
			return
		}
		perms, err := a.store.LoadPerms(r.Context(), campaign)
		if err != nil {
			writeJSON(w, 500, map[string]string{"error": "could not load permissions"})
			return
		}
		if !perms.Allowed(u.ID, room.CapQuestStatus) {
			writeJSON(w, 403, map[string]string{"error": "permission denied: quest.status"})
			return
		}
		var hidden bool
		if err = a.store.pool.QueryRow(r.Context(), `SELECT hidden FROM quests WHERE id=$1 AND campaign_id=$2`, id, campaign).Scan(&hidden); err != nil || hidden {
			writeJSON(w, 404, map[string]string{"error": "quest not found"})
			return
		}
	}
	allowed := map[string]string{"title": "title", "description": "description", "status": "status", "hidden": "hidden", "sort_order": "sort_order"}
	if role != "dm" {
		allowed = map[string]string{"status": "status"}
	}
	if err := validQuestFields(fields); err != nil {
		writeJSON(w, 400, map[string]string{"error": "invalid quest fields"})
		return
	}
	sets := []string{}
	args := []any{id, campaign}
	for key, value := range fields {
		col, ok := allowed[key]
		if !ok {
			writeJSON(w, 400, map[string]string{"error": "invalid quest field"})
			return
		}
		if key == "title" && strings.TrimSpace(value.(string)) == "" {
			writeJSON(w, 400, map[string]string{"error": "title is required"})
			return
		}
		if key == "sort_order" {
			value = int(value.(float64))
		}
		args = append(args, value)
		sets = append(sets, col+"=$"+strconv.Itoa(len(args)))
	}
	row := a.store.pool.QueryRow(r.Context(), `UPDATE quests SET `+strings.Join(sets, ",")+` WHERE id=$1 AND campaign_id=$2 RETURNING id::text,campaign_id::text,title,description,status,hidden,sort_order`, args...)
	var q Quest
	err := row.Scan(&q.ID, &q.CampaignID, &q.Title, &q.Description, &q.Status, &q.Hidden, &q.SortOrder)
	if err != nil {
		writeJSON(w, 404, map[string]string{"error": "quest not found"})
		return
	}
	q.Objectives = []QuestObjective{}
	a.hub.Notify(campaign, "quests.changed")
	writeJSON(w, 200, q)
}

func (a *app) questOrder(w http.ResponseWriter, r *http.Request) {
	_, role, ok := a.questAccess(w, r)
	if !ok {
		return
	}
	if role != "dm" {
		writeJSON(w, 403, map[string]string{"error": "DM membership required"})
		return
	}
	var in struct {
		IDs []string `json:"ids"`
	}
	if decode(r, &in) != nil || in.IDs == nil {
		writeJSON(w, 400, map[string]string{"error": "ids are required"})
		return
	}
	tx, err := a.store.pool.Begin(r.Context())
	if err != nil {
		writeJSON(w, 500, map[string]string{"error": "could not reorder quests"})
		return
	}
	defer tx.Rollback(r.Context())
	var count int
	if err = tx.QueryRow(r.Context(), `SELECT count(*) FROM quests WHERE campaign_id=$1`, r.PathValue("id")).Scan(&count); err != nil {
		writeJSON(w, 500, map[string]string{"error": "could not reorder quests"})
		return
	}
	if count != len(in.IDs) {
		writeJSON(w, 400, map[string]string{"error": "invalid quest order"})
		return
	}
	seen := map[string]bool{}
	for i, id := range in.IDs {
		if seen[id] {
			err = errors.New("duplicate id")
			break
		}
		seen[id] = true
		tag, e := tx.Exec(r.Context(), `UPDATE quests SET sort_order=$1 WHERE id=$2 AND campaign_id=$3`, i, id, r.PathValue("id"))
		if e != nil || tag.RowsAffected() == 0 {
			err = errors.New("invalid id")
			break
		}
	}
	if err != nil {
		writeJSON(w, 400, map[string]string{"error": "invalid quest order"})
		return
	}
	if tx.Commit(r.Context()) != nil {
		writeJSON(w, 500, map[string]string{"error": "could not reorder quests"})
		return
	}
	a.hub.Notify(r.PathValue("id"), "quests.changed")
	w.WriteHeader(204)
}

func (a *app) objectives(w http.ResponseWriter, r *http.Request) {
	u, role, ok := a.questAccess(w, r)
	if !ok {
		return
	}
	campaign, qid := r.PathValue("id"), r.PathValue("quest")
	if role != "dm" {
		writeJSON(w, 403, map[string]string{"error": "DM membership required"})
		return
	}
	var in struct {
		Text      string `json:"text"`
		Done      bool   `json:"done"`
		Hidden    bool   `json:"hidden"`
		SortOrder int    `json:"sort_order"`
	}
	if decode(r, &in) != nil || strings.TrimSpace(in.Text) == "" {
		writeJSON(w, 400, map[string]string{"error": "text is required"})
		return
	}
	var o QuestObjective
	err := a.store.pool.QueryRow(r.Context(), `INSERT INTO quest_objectives(quest_id,text,done,hidden,sort_order) SELECT id,$2,$3,$4,$5 FROM quests WHERE id=$1 AND campaign_id=$6 RETURNING id::text,text,done,hidden,sort_order`, qid, strings.TrimSpace(in.Text), in.Done, in.Hidden, in.SortOrder, campaign).Scan(&o.ID, &o.Text, &o.Done, &o.Hidden, &o.SortOrder)
	if err != nil {
		writeJSON(w, 404, map[string]string{"error": "quest not found"})
		return
	}
	_ = u
	a.hub.Notify(campaign, "quests.changed")
	writeJSON(w, 201, o)
}

func (a *app) objective(w http.ResponseWriter, r *http.Request) {
	u, role, ok := a.questAccess(w, r)
	if !ok {
		return
	}
	campaign, qid, oid := r.PathValue("id"), r.PathValue("quest"), r.PathValue("objective")
	if r.Method == http.MethodDelete {
		if role != "dm" {
			writeJSON(w, 403, map[string]string{"error": "DM membership required"})
			return
		}
		tag, err := a.store.pool.Exec(r.Context(), `DELETE FROM quest_objectives o USING quests q WHERE o.quest_id=q.id AND q.campaign_id=$1 AND q.id=$2 AND o.id=$3`, campaign, qid, oid)
		if err != nil || tag.RowsAffected() == 0 {
			writeJSON(w, 404, map[string]string{"error": "objective not found"})
			return
		}
		a.hub.Notify(campaign, "quests.changed")
		w.WriteHeader(204)
		return
	}
	var fields map[string]any
	if decode(r, &fields) != nil || len(fields) == 0 {
		writeJSON(w, 400, map[string]string{"error": "invalid objective fields"})
		return
	}
	allowed := map[string]string{"text": "text", "done": "done", "hidden": "hidden", "sort_order": "sort_order"}
	if role != "dm" {
		if len(fields) != 1 {
			writeJSON(w, 403, map[string]string{"error": "players may only change done"})
			return
		}
		if _, ok := fields["done"]; !ok {
			writeJSON(w, 403, map[string]string{"error": "players may only change done"})
			return
		}
		perms, err := a.store.LoadPerms(r.Context(), campaign)
		if err != nil {
			writeJSON(w, 500, map[string]string{"error": "could not load permissions"})
			return
		}
		if !perms.Allowed(u.ID, room.CapQuestStatus) {
			writeJSON(w, 403, map[string]string{"error": "permission denied: quest.status"})
			return
		}
		var hidden bool
		err = a.store.pool.QueryRow(r.Context(), `SELECT q.hidden OR o.hidden FROM quests q JOIN quest_objectives o ON o.quest_id=q.id WHERE q.id=$1 AND q.campaign_id=$2 AND o.id=$3`, qid, campaign, oid).Scan(&hidden)
		if err != nil || hidden {
			writeJSON(w, 404, map[string]string{"error": "objective not found"})
			return
		}
		allowed = map[string]string{"done": "done"}
	}
	sets := []string{}
	args := []any{campaign, qid, oid}
	for key, value := range fields {
		col, ok := allowed[key]
		if !ok {
			writeJSON(w, 400, map[string]string{"error": "invalid objective field"})
			return
		}
		if key == "text" {
			s, ok := value.(string)
			if !ok || strings.TrimSpace(s) == "" {
				writeJSON(w, 400, map[string]string{"error": "text is required"})
				return
			}
		}
		if key == "done" || key == "hidden" {
			if _, ok := value.(bool); !ok {
				writeJSON(w, 400, map[string]string{"error": "invalid objective fields"})
				return
			}
		}
		if key == "sort_order" {
			n, ok := value.(float64)
			if !ok {
				writeJSON(w, 400, map[string]string{"error": "invalid objective fields"})
				return
			}
			value = int(n)
		}
		args = append(args, value)
		sets = append(sets, col+"=$"+strconv.Itoa(len(args)))
	}
	var o QuestObjective
	err := a.store.pool.QueryRow(r.Context(), `UPDATE quest_objectives o SET `+strings.Join(sets, ",")+` FROM quests q WHERE q.id=o.quest_id AND q.campaign_id=$1 AND q.id=$2 AND o.id=$3 RETURNING o.id::text,o.text,o.done,o.hidden,o.sort_order`, args...).Scan(&o.ID, &o.Text, &o.Done, &o.Hidden, &o.SortOrder)
	if err != nil {
		writeJSON(w, 404, map[string]string{"error": "objective not found"})
		return
	}
	a.hub.Notify(campaign, "quests.changed")
	writeJSON(w, 200, o)
}

func (a *app) objectiveOrder(w http.ResponseWriter, r *http.Request) {
	_, role, ok := a.questAccess(w, r)
	if !ok {
		return
	}
	if role != "dm" {
		writeJSON(w, 403, map[string]string{"error": "DM membership required"})
		return
	}
	var in struct {
		IDs []string `json:"ids"`
	}
	if decode(r, &in) != nil || in.IDs == nil {
		writeJSON(w, 400, map[string]string{"error": "ids are required"})
		return
	}
	campaign, qid := r.PathValue("id"), r.PathValue("quest")
	tx, err := a.store.pool.Begin(r.Context())
	if err != nil {
		writeJSON(w, 500, map[string]string{"error": "could not reorder objectives"})
		return
	}
	defer tx.Rollback(r.Context())
	var count int
	if err = tx.QueryRow(r.Context(), `SELECT count(*) FROM quest_objectives o JOIN quests q ON q.id=o.quest_id WHERE q.campaign_id=$1 AND q.id=$2`, campaign, qid).Scan(&count); err != nil {
		writeJSON(w, 500, map[string]string{"error": "could not reorder objectives"})
		return
	}
	if count != len(in.IDs) {
		writeJSON(w, 400, map[string]string{"error": "invalid objective order"})
		return
	}
	seen := map[string]bool{}
	for i, id := range in.IDs {
		if seen[id] {
			err = errors.New("duplicate id")
			break
		}
		seen[id] = true
		tag, e := tx.Exec(r.Context(), `UPDATE quest_objectives o SET sort_order=$1 FROM quests q WHERE q.id=o.quest_id AND q.campaign_id=$2 AND q.id=$3 AND o.id=$4`, i, campaign, qid, id)
		if e != nil || tag.RowsAffected() == 0 {
			err = errors.New("invalid id")
			break
		}
	}
	if err != nil {
		writeJSON(w, 400, map[string]string{"error": "invalid objective order"})
		return
	}
	if tx.Commit(r.Context()) != nil {
		writeJSON(w, 500, map[string]string{"error": "could not reorder objectives"})
		return
	}
	a.hub.Notify(campaign, "quests.changed")
	w.WriteHeader(204)
}

func validQuestFields(fields map[string]any) error {
	for k, v := range fields {
		switch k {
		case "title", "description", "status":
			if _, ok := v.(string); !ok {
				return errors.New("invalid text")
			}
			if k == "status" {
				s := v.(string)
				if s != "active" && s != "completed" && s != "failed" {
					return errors.New("invalid status")
				}
			}
		case "hidden":
			if _, ok := v.(bool); !ok {
				return errors.New("invalid bool")
			}
		case "sort_order":
			if _, ok := v.(float64); !ok {
				return errors.New("invalid order")
			}
		default:
			return errors.New("unknown field")
		}
	}
	return nil
}
