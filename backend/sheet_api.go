package main

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"

	"dnd-os/backend/room"
)

func sheetError(w http.ResponseWriter, err error) {
	switch {
	case errors.Is(err, ErrNotFound):
		writeJSON(w, 404, map[string]string{"error": "sheet not found"})
	case errors.Is(err, ErrForbidden):
		writeJSON(w, 403, map[string]string{"error": "sheet access denied"})
	case errors.Is(err, ErrInvalidSheet):
		writeJSON(w, 400, map[string]string{"error": err.Error()})
	case errors.Is(err, ErrSlotTaken):
		writeJSON(w, 409, map[string]string{"error": "You already have a character in that campaign. Set that character to Unassigned first."})
	case errors.Is(err, ErrConflict):
		writeJSON(w, 409, map[string]string{"error": "This sheet changed in another tab or device. Reload the page and try again."})
	default:
		writeJSON(w, 500, map[string]string{"error": "sheet request failed"})
	}
}
func (a *app) sheets(w http.ResponseWriter, r *http.Request) {
	u, ok := a.account(w, r)
	if !ok {
		return
	}
	if r.Method == http.MethodGet {
		items, err := a.store.ListSheets(r.Context(), u.ID, r.URL.Query().Get("archived") == "true", r.URL.Query().Get("campaign"))
		if err != nil {
			sheetError(w, err)
			return
		}
		writeJSON(w, 200, items)
		return
	}
	var in struct {
		OwnerAccountID string    `json:"owner_account_id"`
		CampaignID     *string   `json:"campaign_id"`
		RulesVersion   int       `json:"rules_version"`
		Data           SheetData `json:"data"`
	}
	if decode(r, &in) != nil {
		sheetError(w, ErrInvalidSheet)
		return
	}
	if in.RulesVersion == 0 {
		in.RulesVersion = 2024
	}
	item, err := a.store.CreateSheet(r.Context(), u.ID, in.OwnerAccountID, in.CampaignID, in.RulesVersion, in.Data)
	if err != nil {
		sheetError(w, err)
		return
	}
	writeJSON(w, 201, item)
}
func (a *app) sheet(w http.ResponseWriter, r *http.Request) {
	u, ok := a.account(w, r)
	if !ok {
		return
	}
	item, err := a.store.Sheet(r.Context(), r.PathValue("id"), u.ID)
	if err != nil {
		sheetError(w, err)
		return
	}
	writeJSON(w, 200, item)
}
func (a *app) updateSheet(w http.ResponseWriter, r *http.Request) {
	u, ok := a.account(w, r)
	if !ok {
		return
	}
	var in struct {
		Revision     int       `json:"revision"`
		RulesVersion int       `json:"rules_version"`
		Data         SheetData `json:"data"`
	}
	if decode(r, &in) != nil {
		sheetError(w, ErrInvalidSheet)
		return
	}
	item, err := a.store.UpdateSheet(r.Context(), r.PathValue("id"), u.ID, in.Revision, in.RulesVersion, in.Data)
	if err != nil {
		sheetError(w, err)
		return
	}
	writeJSON(w, 200, item)
}
func (a *app) assignSheet(w http.ResponseWriter, r *http.Request) {
	u, ok := a.account(w, r)
	if !ok {
		return
	}
	var in struct {
		Revision   int     `json:"revision"`
		CampaignID *string `json:"campaign_id"`
	}
	if decode(r, &in) != nil {
		sheetError(w, ErrInvalidSheet)
		return
	}
	item, err := a.store.AssignSheet(r.Context(), r.PathValue("id"), u.ID, in.Revision, in.CampaignID)
	if err != nil {
		sheetError(w, err)
		return
	}
	writeJSON(w, 200, item)
}
func (a *app) archiveSheet(w http.ResponseWriter, r *http.Request) {
	u, ok := a.account(w, r)
	if !ok {
		return
	}
	var in struct {
		Revision int `json:"revision"`
	}
	if decode(r, &in) != nil {
		sheetError(w, ErrInvalidSheet)
		return
	}
	item, err := a.store.ArchiveSheet(r.Context(), r.PathValue("id"), u.ID, in.Revision)
	if err != nil {
		sheetError(w, err)
		return
	}
	writeJSON(w, 200, item)
}
func (a *app) restoreSheet(w http.ResponseWriter, r *http.Request) {
	u, ok := a.account(w, r)
	if !ok {
		return
	}
	var in struct {
		Revision int `json:"revision"`
	}
	if decode(r, &in) != nil {
		sheetError(w, ErrInvalidSheet)
		return
	}
	item, err := a.store.RestoreSheet(r.Context(), r.PathValue("id"), u.ID, in.Revision)
	if err != nil {
		sheetError(w, err)
		return
	}
	writeJSON(w, 200, item)
}
func (a *app) sheetRolls(w http.ResponseWriter, r *http.Request) {
	u, ok := a.account(w, r)
	if !ok {
		return
	}
	catalog, err := a.store.SheetRolls(r.Context(), r.PathValue("id"), u.ID)
	if err != nil {
		sheetRollError(w, err)
		return
	}
	writeJSON(w, 200, catalog)
}

// rollSheet commits a roll from a saved sheet field. An assigned roll commits inside its campaign room,
// which publishes it once. An unassigned roll goes back to the roller only.
func (a *app) rollSheet(w http.ResponseWriter, r *http.Request) {
	u, ok := a.account(w, r)
	if !ok {
		return
	}
	var body struct {
		SheetRollRequest
		Campaign json.RawMessage `json:"campaign_id"`
	}
	r.Body = http.MaxBytesReader(nil, r.Body, 1<<20)
	defer r.Body.Close()
	dec := json.NewDecoder(r.Body)
	dec.DisallowUnknownFields()
	if dec.Decode(&body) != nil || dec.Decode(new(any)) != io.EOF || body.Revision < 1 ||
		json.Unmarshal(body.Campaign, &body.CampaignID) != nil {
		sheetRollError(w, fmt.Errorf("%w: unknown or malformed fields", ErrInvalidRoll))
		return
	}
	in := body.SheetRollRequest
	id := r.PathValue("id")
	if in.CampaignID == nil {
		result, err := a.store.RollSheet(r.Context(), u, id, in)
		if err != nil {
			sheetRollError(w, err)
			return
		}
		writeJSON(w, 200, result)
		return
	}
	// Check the assignment before loading a room, so a request cannot open rooms for other campaigns.
	item, err := a.store.Sheet(r.Context(), id, u.ID)
	if err != nil {
		sheetRollError(w, err)
		return
	}
	if item.CampaignID == nil || *item.CampaignID != *in.CampaignID {
		sheetRollError(w, ErrConflict)
		return
	}
	rm, err := a.hub.Get(r.Context(), *in.CampaignID)
	if err != nil {
		sheetRollError(w, err)
		return
	}
	var result SheetRollResult
	_, err = rm.CommitRoll(r.Context(), func(ctx context.Context) (room.DiceRoll, error) {
		var err error
		result, err = a.store.RollSheet(ctx, u, id, in)
		return result.Roll, err
	})
	if err != nil {
		sheetRollError(w, err)
		return
	}
	writeJSON(w, 200, result)
}

func sheetRollError(w http.ResponseWriter, err error) {
	if errors.Is(err, ErrInvalidRoll) {
		writeJSON(w, 400, map[string]string{"error": err.Error()})
		return
	}
	sheetError(w, err)
}
