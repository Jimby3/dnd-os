package main

import (
	"context"
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"
	"strings"

	"github.com/jackc/pgx/v5"
)

type Asset struct {
	ID         string `json:"id"`
	Name       string `json:"name"`
	Kind       string `json:"kind"`
	Visibility string `json:"visibility"`
	ImageURL   string `json:"image_url"`
	Favorite   bool   `json:"favorite"`
	CanDelete  bool   `json:"can_delete"`
	Owner      bool   `json:"-"`
}

const (
	maxAssetSize    = 10 << 20
	maxMapAssetSize = 25 << 20
)

// assetLimit returns the largest upload size for an asset kind.
func assetLimit(kind string) int64 {
	if kind == "map" {
		return maxMapAssetSize
	}
	return maxAssetSize
}

func validAssetSize(kind string, size int64) bool { return size > 0 && size <= assetLimit(kind) }

func (s *Store) SearchAssets(ctx context.Context, accountID, name, kind string, isDM bool) ([]Asset, error) {
	rows, err := s.pool.Query(ctx, `SELECT a.id::text,a.name,a.kind,a.visibility,EXISTS(SELECT 1 FROM asset_favorites f WHERE f.asset_id=a.id AND f.account_id=$1),COALESCE(a.owner_account_id=$1,false)
		FROM assets a WHERE a.deleted_at IS NULL AND a.visibility IN ('shared','builtin') AND ($2='' OR a.name ILIKE '%'||$2||'%') AND ($3='' OR a.kind=$3)
		UNION ALL
		SELECT a.id::text,a.name,a.kind,a.visibility,EXISTS(SELECT 1 FROM asset_favorites f WHERE f.asset_id=a.id AND f.account_id=$1),COALESCE(a.owner_account_id=$1,false)
		FROM assets a WHERE a.deleted_at IS NULL AND a.visibility='private' AND a.owner_account_id=$1 AND ($2='' OR a.name ILIKE '%'||$2||'%') AND ($3='' OR a.kind=$3)
		ORDER BY 2`, accountID, name, kind)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	items := []Asset{}
	for rows.Next() {
		var a Asset
		if err := rows.Scan(&a.ID, &a.Name, &a.Kind, &a.Visibility, &a.Favorite, &a.Owner); err != nil {
			return nil, err
		}
		a.ImageURL = "/api/assets/" + a.ID + "/image"
		a.CanDelete = a.Visibility != "builtin" && (a.Owner || (a.Visibility == "shared" && isDM))
		items = append(items, a)
	}
	return items, rows.Err()
}

func (a *app) assets(w http.ResponseWriter, r *http.Request) {
	u, ok := a.account(w, r)
	if !ok {
		return
	}
	campaign := r.PathValue("id")
	if _, err := a.store.CampaignRole(r.Context(), campaign, u.ID); err != nil {
		writeJSON(w, 403, map[string]string{"error": "campaign membership required"})
		return
	}
	if r.Method == http.MethodPost {
		a.uploadAsset(w, r, u.ID, campaign)
		return
	}
	kind, name := r.URL.Query().Get("kind"), strings.TrimSpace(r.URL.Query().Get("name"))
	if kind != "" && kind != "map" && kind != "token" && kind != "effect" && kind != "prop" {
		writeJSON(w, 400, map[string]string{"error": "invalid asset kind"})
		return
	}
	role, _ := a.store.CampaignRole(r.Context(), campaign, u.ID)
	items, err := a.store.SearchAssets(r.Context(), u.ID, name, kind, role == string(RoleDM))
	if err != nil {
		writeJSON(w, 500, map[string]string{"error": "could not search assets"})
		return
	}
	for i := range items {
		items[i].ImageURL += "?campaign=" + campaign
	}
	writeJSON(w, 200, map[string]any{"assets": items})
}

func (a *app) uploadAsset(w http.ResponseWriter, r *http.Request, account, campaign string) {
	r.Body = http.MaxBytesReader(w, r.Body, maxMapAssetSize+(1<<20))
	if err := r.ParseMultipartForm(10 << 20); err != nil {
		writeJSON(w, 400, map[string]string{"error": "invalid or oversized upload"})
		return
	}
	file, _, err := r.FormFile("file")
	if err != nil {
		writeJSON(w, 400, map[string]string{"error": "image file is required"})
		return
	}
	defer file.Close()
	name := strings.TrimSpace(r.FormValue("name"))
	kind := r.FormValue("kind")
	visibility := r.FormValue("visibility")
	if name == "" || len(name) > 120 || (kind != "map" && kind != "token" && kind != "effect" && kind != "prop") {
		writeJSON(w, 400, map[string]string{"error": "name and valid kind are required"})
		return
	}
	if visibility != "private" {
		visibility = "shared"
	}
	data, err := io.ReadAll(io.LimitReader(file, assetLimit(kind)+1))
	if err != nil || !validAssetSize(kind, int64(len(data))) {
		writeJSON(w, 400, map[string]string{"error": fmt.Sprintf("image must be between 1 byte and %d MiB for kind %s", assetLimit(kind)>>20, kind)})
		return
	}
	mimeType := http.DetectContentType(data)
	if mimeType != "image/png" && mimeType != "image/jpeg" && mimeType != "image/webp" {
		writeJSON(w, 400, map[string]string{"error": "only PNG, JPEG, and WebP images are accepted"})
		return
	}
	ext := map[string]string{"image/png": ".png", "image/jpeg": ".jpg", "image/webp": ".webp"}[mimeType]
	root := os.Getenv("ASSET_DIR")
	if root == "" {
		root = "/var/lib/dnd-os/assets"
	}
	if err = os.MkdirAll(root, 0750); err != nil {
		writeJSON(w, 500, map[string]string{"error": "could not store image"})
		return
	}
	path, err := os.CreateTemp(root, "asset-*")
	if err != nil {
		writeJSON(w, 500, map[string]string{"error": "could not store image"})
		return
	}
	stored := path.Name() + ext
	if _, err = path.Write(data); err == nil {
		err = path.Close()
	} else {
		_ = path.Close()
	}
	if err != nil {
		_ = os.Remove(path.Name())
		writeJSON(w, 500, map[string]string{"error": "could not store image"})
		return
	}
	if err = os.Rename(path.Name(), stored); err != nil {
		_ = os.Remove(path.Name())
		writeJSON(w, 500, map[string]string{"error": "could not store image"})
		return
	}
	var out Asset
	err = a.store.pool.QueryRow(r.Context(), `INSERT INTO assets(name,kind,owner_account_id,upload_campaign_id,visibility,image_path,mime_type) VALUES($1,$2,$3,$4,$5,$6,$7) RETURNING id::text,name,kind,visibility`, name, kind, account, campaign, visibility, stored, mimeType).Scan(&out.ID, &out.Name, &out.Kind, &out.Visibility)
	if err != nil {
		_ = os.Remove(stored)
		writeJSON(w, 500, map[string]string{"error": "could not save asset"})
		return
	}
	out.ImageURL = "/api/assets/" + out.ID + "/image"
	writeJSON(w, 201, out)
}

func (a *app) assetFavorite(w http.ResponseWriter, r *http.Request) {
	u, ok := a.account(w, r)
	if !ok {
		return
	}
	id := r.PathValue("asset")
	if r.Method == http.MethodPut {
		_, err := a.store.pool.Exec(r.Context(), `INSERT INTO asset_favorites(account_id,asset_id) SELECT $1,id FROM assets WHERE id=$2 AND visibility IN ('shared','builtin') AND deleted_at IS NULL ON CONFLICT DO NOTHING`, u.ID, id)
		if err != nil {
			writeJSON(w, 404, map[string]string{"error": "asset not found"})
			return
		}
	} else {
		_, err := a.store.pool.Exec(r.Context(), `DELETE FROM asset_favorites WHERE account_id=$1 AND asset_id=$2`, u.ID, id)
		if err != nil {
			writeJSON(w, 500, map[string]string{"error": "could not remove favorite"})
			return
		}
	}
	w.WriteHeader(204)
}

func (a *app) deleteAsset(w http.ResponseWriter, r *http.Request) {
	u, ok := a.account(w, r)
	if !ok {
		return
	}
	var owner, campaign, visibility string
	err := a.store.pool.QueryRow(r.Context(), `SELECT COALESCE(owner_account_id::text,''),COALESCE(upload_campaign_id::text,''),visibility FROM assets WHERE id=$1 AND deleted_at IS NULL`, r.PathValue("asset")).Scan(&owner, &campaign, &visibility)
	if errors.Is(err, pgx.ErrNoRows) {
		writeJSON(w, 404, map[string]string{"error": "asset not found"})
		return
	}
	if err != nil {
		writeJSON(w, 500, map[string]string{"error": "could not load asset"})
		return
	}
	role := ""
	if campaign := r.URL.Query().Get("campaign"); campaign != "" {
		role, _ = a.store.CampaignRole(r.Context(), campaign, u.ID)
	}
	if visibility == "builtin" || (visibility == "private" && owner != u.ID) || (visibility == "shared" && owner != u.ID && role != "dm") {
		writeJSON(w, 403, map[string]string{"error": "asset deletion forbidden"})
		return
	}
	_, err = a.store.pool.Exec(r.Context(), `UPDATE assets SET deleted_at=now() WHERE id=$1`, r.PathValue("asset"))
	if err != nil {
		writeJSON(w, 500, map[string]string{"error": "could not remove asset"})
		return
	}
	w.WriteHeader(204)
}

func (a *app) assetImage(w http.ResponseWriter, r *http.Request) {
	u, ok := a.account(w, r)
	if !ok {
		return
	}
	id, campaign := r.PathValue("asset"), r.URL.Query().Get("campaign")
	var owner, visibility, path, mimeType string
	var deleted bool
	err := a.store.pool.QueryRow(r.Context(), `SELECT COALESCE(owner_account_id::text,''),visibility,image_path,mime_type,deleted_at IS NOT NULL FROM assets WHERE id=$1`, id).Scan(&owner, &visibility, &path, &mimeType, &deleted)
	if err != nil {
		writeJSON(w, 404, map[string]string{"error": "asset not found"})
		return
	}
	member := false
	if campaign != "" {
		_, e := a.store.CampaignRole(r.Context(), campaign, u.ID)
		member = e == nil
	}
	placed := false
	if campaign != "" {
		_ = a.store.pool.QueryRow(r.Context(), `SELECT EXISTS(SELECT 1 FROM room_state r WHERE r.campaign_id=$1 AND (r.state->'map'->>'asset_id'=$2 OR EXISTS(SELECT 1 FROM jsonb_each(r.state->'assets') a WHERE a.value->>'asset_id'=$2) OR EXISTS(SELECT 1 FROM jsonb_each(r.state->'tokens') t WHERE t.value->>'asset_id'=$2)))`, campaign, id).Scan(&placed)
	}
	allowed := member && (visibility == "shared" || visibility == "builtin" || owner == u.ID || placed)
	if visibility == "private" && owner == u.ID {
		allowed = true
	}
	if deleted && !placed {
		allowed = false
	}
	if !allowed {
		writeJSON(w, 403, map[string]string{"error": "asset access forbidden"})
		return
	}
	if visibility == "builtin" && strings.HasPrefix(path, "/") {
		w.Header().Set("Cache-Control", "private, max-age=3600")
		http.Redirect(w, r, path, http.StatusTemporaryRedirect)
		return
	}
	w.Header().Set("Content-Type", mimeType)
	w.Header().Set("X-Content-Type-Options", "nosniff")
	http.ServeFile(w, r, path)
}
