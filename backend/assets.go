package main

import (
	"context"
	"encoding/json"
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
	CanRename  bool   `json:"can_rename"`
	// ThumbURL is a small preview. Builtin art has a static file, so it skips the image redirect.
	ThumbURL    string  `json:"thumb_url"`
	GridSize    *int    `json:"grid_size"`
	GridOffsetX int     `json:"grid_offset_x"`
	GridOffsetY int     `json:"grid_offset_y"`
	Category    *string `json:"category"`
	// Walls is the count of walls the map loads with (task 382).
	Walls int  `json:"walls"`
	Owner bool `json:"-"`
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

// thumbURL returns the static preview of a builtin asset, or the image URL. Builtin maps have a `.thumb.webp` file beside the image.
func thumbURL(a Asset, path string) string {
	if a.Visibility != "builtin" || !strings.HasPrefix(path, "/") {
		return a.ImageURL
	}
	if a.Kind == "map" {
		return strings.TrimSuffix(path, ".webp") + ".thumb.webp"
	}
	return path
}

// SearchAssets lists the library for the DM of campaignID: builtin assets, the DM's own, and shared ones uploaded in that campaign.
// Favorites sort first, then names. shortcut: 500 rows at most, add paging when a library grows past it.
func (s *Store) SearchAssets(ctx context.Context, accountID, campaignID, name, kind string) ([]Asset, error) {
	rows, err := s.pool.Query(ctx, `SELECT * FROM (SELECT a.id::text,a.name AS name,a.kind,a.visibility,EXISTS(SELECT 1 FROM asset_favorites f WHERE f.asset_id=a.id AND f.account_id=$1) AS fav,COALESCE(a.owner_account_id=$1,false),a.image_path,a.grid_size,a.grid_offset_x,a.grid_offset_y,a.category,COALESCE(jsonb_array_length(a.walls),0)
		FROM assets a WHERE a.deleted_at IS NULL AND (a.visibility='builtin' OR (a.visibility='shared' AND (a.upload_campaign_id=$4::uuid OR a.owner_account_id=$1))) AND ($2='' OR a.name ILIKE '%'||$2||'%') AND ($3='' OR a.kind=$3)
		UNION ALL
		SELECT a.id::text,a.name,a.kind,a.visibility,EXISTS(SELECT 1 FROM asset_favorites f WHERE f.asset_id=a.id AND f.account_id=$1),COALESCE(a.owner_account_id=$1,false),a.image_path,a.grid_size,a.grid_offset_x,a.grid_offset_y,a.category,COALESCE(jsonb_array_length(a.walls),0)
		FROM assets a WHERE a.deleted_at IS NULL AND a.visibility='private' AND a.owner_account_id=$1 AND ($2='' OR a.name ILIKE '%'||$2||'%') AND ($3='' OR a.kind=$3)
		) u ORDER BY fav DESC, lower(name), id LIMIT 500`, accountID, name, kind, campaignID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	items := []Asset{}
	for rows.Next() {
		var a Asset
		var path string
		if err := rows.Scan(&a.ID, &a.Name, &a.Kind, &a.Visibility, &a.Favorite, &a.Owner, &path, &a.GridSize, &a.GridOffsetX, &a.GridOffsetY, &a.Category, &a.Walls); err != nil {
			return nil, err
		}
		a.ImageURL = "/api/assets/" + a.ID + "/image"
		if a.Visibility == "builtin" && strings.HasPrefix(path, "/") {
			a.ImageURL = path
		}
		a.ThumbURL = thumbURL(a, path)
		a.CanDelete = a.Visibility != "builtin" && (a.Owner || a.Visibility == "shared")
		a.CanRename = a.Owner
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
	role, err := a.store.CampaignRole(r.Context(), campaign, u.ID)
	if err != nil {
		writeJSON(w, 403, map[string]string{"error": "campaign membership required"})
		return
	}
	if role != string(RoleDM) {
		writeJSON(w, 403, map[string]string{"error": "only the DM can use the asset library"})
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
	items, err := a.store.SearchAssets(r.Context(), u.ID, campaign, name, kind)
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
	file, header, err := r.FormFile("file")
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
	var grid *int
	var walls [][4]float64
	lower := strings.ToLower(header.Filename)
	if kind == "map" && (strings.HasSuffix(lower, ".dd2vtt") || strings.HasSuffix(lower, ".uvtt") || strings.HasPrefix(strings.TrimSpace(string(data[:min(len(data), 64)])), "{")) {
		var g int
		if data, _, g, walls, err = parseUVTT(data); err != nil {
			writeJSON(w, 400, map[string]string{"error": err.Error()})
			return
		}
		grid = &g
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
	var wallJSON []byte
	if walls != nil {
		wallJSON, _ = json.Marshal(walls)
	}
	err = a.store.pool.QueryRow(r.Context(), `INSERT INTO assets(name,kind,owner_account_id,upload_campaign_id,visibility,image_path,mime_type,grid_size,walls) VALUES($1,$2,$3,$4,$5,$6,$7,$8,$9) RETURNING id::text,name,kind,visibility,grid_size`, name, kind, account, campaign, visibility, stored, mimeType, grid, wallJSON).Scan(&out.ID, &out.Name, &out.Kind, &out.Visibility, &out.GridSize)
	if err != nil {
		_ = os.Remove(stored)
		writeJSON(w, 500, map[string]string{"error": "could not save asset"})
		return
	}
	out.ImageURL = "/api/assets/" + out.ID + "/image"
	out.Walls = len(walls)
	writeJSON(w, 201, out)
}

func (a *app) assetFavorite(w http.ResponseWriter, r *http.Request) {
	u, ok := a.account(w, r)
	if !ok {
		return
	}
	id := r.PathValue("asset")
	if r.Method == http.MethodPut {
		_, err := a.store.pool.Exec(r.Context(), `INSERT INTO asset_favorites(account_id,asset_id) SELECT $1,id FROM assets WHERE id=$2 AND deleted_at IS NULL AND (visibility='builtin' OR (visibility='shared' AND (owner_account_id=$1 OR upload_campaign_id IN (SELECT campaign_id FROM campaign_memberships WHERE account_id=$1)))) ON CONFLICT DO NOTHING`, u.ID, id)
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

// renameAsset sets the name or the visibility (shared or private) of an asset. Only its owner can change it.
func (a *app) renameAsset(w http.ResponseWriter, r *http.Request) {
	u, ok := a.account(w, r)
	if !ok {
		return
	}
	var body struct {
		Name       *string `json:"name"`
		Visibility *string `json:"visibility"`
	}
	if err := json.NewDecoder(io.LimitReader(r.Body, 4096)).Decode(&body); err != nil || (body.Name == nil && body.Visibility == nil) {
		writeJSON(w, 400, map[string]string{"error": "invalid JSON body"})
		return
	}
	name := ""
	if body.Name != nil {
		name = strings.TrimSpace(*body.Name)
		if name == "" || len(name) > 120 {
			writeJSON(w, 400, map[string]string{"error": "name must be 1 to 120 characters"})
			return
		}
	}
	visibility := ""
	if body.Visibility != nil {
		visibility = *body.Visibility
		if visibility != "shared" && visibility != "private" {
			writeJSON(w, 400, map[string]string{"error": "visibility must be shared or private"})
			return
		}
	}
	var owner string
	err := a.store.pool.QueryRow(r.Context(), `SELECT COALESCE(owner_account_id::text,'') FROM assets WHERE id=$1 AND deleted_at IS NULL`, r.PathValue("asset")).Scan(&owner)
	if errors.Is(err, pgx.ErrNoRows) {
		writeJSON(w, 404, map[string]string{"error": "asset not found"})
		return
	}
	if err != nil {
		writeJSON(w, 500, map[string]string{"error": "could not load asset"})
		return
	}
	if owner != u.ID {
		writeJSON(w, 403, map[string]string{"error": "only the owner can change an asset"})
		return
	}
	if _, err = a.store.pool.Exec(r.Context(), `UPDATE assets SET name=COALESCE(NULLIF($1,''),name),visibility=COALESCE(NULLIF($2,''),visibility) WHERE id=$3`, name, visibility, r.PathValue("asset")); err != nil {
		writeJSON(w, 500, map[string]string{"error": "could not change asset"})
		return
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
	if campaign != "" {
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
	var owner, home, visibility, path, mimeType string
	var deleted bool
	err := a.store.pool.QueryRow(r.Context(), `SELECT COALESCE(owner_account_id::text,''),COALESCE(upload_campaign_id::text,''),visibility,image_path,mime_type,deleted_at IS NOT NULL FROM assets WHERE id=$1`, id).Scan(&owner, &home, &visibility, &path, &mimeType, &deleted)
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
	homeDM := false
	if visibility == "shared" && home != "" {
		role, e := a.store.CampaignRole(r.Context(), home, u.ID)
		homeDM = e == nil && role == string(RoleDM)
	}
	allowed := owner == u.ID || homeDM || (member && (visibility == "builtin" || placed))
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
