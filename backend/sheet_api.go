package main

import (
	"errors"
	"net/http"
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
