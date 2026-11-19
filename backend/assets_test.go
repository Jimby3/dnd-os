package main

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"testing"
	"time"
)

func TestAssetUploadSizeLimit(t *testing.T) {
	if !validAssetSize("token", 1) || !validAssetSize("token", maxAssetSize) || !validAssetSize("map", maxMapAssetSize) {
		t.Fatal("valid asset size rejected")
	}
	if validAssetSize("token", 0) || validAssetSize("token", maxAssetSize+1) || validAssetSize("map", maxMapAssetSize+1) {
		t.Fatal("invalid asset size accepted")
	}
	if !validAssetSize("map", 20<<20) || validAssetSize("token", 20<<20) {
		t.Fatal("20 MiB must pass for maps and fail for tokens")
	}
}

func TestThumbURL(t *testing.T) {
	builtinMap := Asset{Kind: "map", Visibility: "builtin", ImageURL: "/api/assets/x/image"}
	if got := thumbURL(builtinMap, "/maps/inn.webp"); got != "/maps/inn.thumb.webp" {
		t.Fatalf("builtin map thumb=%s", got)
	}
	if got := thumbURL(Asset{Kind: "token", Visibility: "builtin"}, "/tokens/orc.webp"); got != "/tokens/orc.webp" {
		t.Fatalf("builtin token thumb=%s", got)
	}
	upload := Asset{Kind: "map", Visibility: "shared", ImageURL: "/api/assets/y/image"}
	if got := thumbURL(upload, "/var/lib/dnd-os/assets/a.webp"); got != "/api/assets/y/image" {
		t.Fatalf("upload thumb=%s", got)
	}
}

func TestSearchAssetsReturnsBuiltinGridAndHidesRetiredRows(t *testing.T) {
	if os.Getenv("PGHOST") == "" {
		t.Skip("set PGHOST and related PG* variables to a migrated test database")
	}
	ctx := context.Background()
	store, err := NewStore(ctx)
	if err != nil {
		t.Fatal(err)
	}
	defer store.Close()
	dm, campaign, err := store.CreateOwner(ctx, fmt.Sprintf("assets-grid-%d@example.invalid", time.Now().UnixNano()), "DM", "password123", "Assets")
	if err != nil {
		t.Fatal(err)
	}
	maps, err := store.SearchAssets(ctx, dm.ID, campaign.ID, "", "map")
	if err != nil {
		t.Fatal(err)
	}
	cells := map[string]int{}
	for _, a := range maps {
		if a.Visibility != "builtin" {
			continue
		}
		if a.GridSize == nil || a.ThumbURL == a.ImageURL || !strings.HasPrefix(a.ImageURL, "/maps/") {
			t.Fatalf("builtin map %s lacks grid or thumb: %+v", a.Name, a)
		}
		cells[a.Name] = *a.GridSize
	}
	if len(cells) != 4 || cells["Dwarven Forge Cavern"] != 96 || cells["Roadside Inn"] != 80 {
		t.Fatalf("builtin maps=%v", cells)
	}
	tokens, err := store.SearchAssets(ctx, dm.ID, campaign.ID, "", "token")
	if err != nil {
		t.Fatal(err)
	}
	heroes, monsters := 0, 0
	for _, a := range tokens {
		if a.Category == nil {
			t.Fatalf("builtin token %s has no category", a.Name)
		}
		if *a.Category == "hero" {
			heroes++
		} else {
			monsters++
		}
		if a.Name == "Knight" || a.Name == "Mage" {
			t.Fatalf("retired row returned: %s", a.Name)
		}
	}
	if heroes != 8 || monsters != 12 {
		t.Fatalf("heroes=%d monsters=%d", heroes, monsters)
	}
}

func TestSearchAssetsReturnsBuiltinEffects(t *testing.T) {
	if os.Getenv("PGHOST") == "" {
		t.Skip("set PGHOST and related PG* variables to a migrated test database")
	}
	ctx := context.Background()
	store, err := NewStore(ctx)
	if err != nil {
		t.Fatal(err)
	}
	defer store.Close()
	dm, campaign, err := store.CreateOwner(ctx, fmt.Sprintf("assets-effects-%d@example.invalid", time.Now().UnixNano()), "DM", "password123", "Effects")
	if err != nil {
		t.Fatal(err)
	}
	effects, err := store.SearchAssets(ctx, dm.ID, campaign.ID, "", "effect")
	if err != nil {
		t.Fatal(err)
	}
	names := []string{}
	for _, a := range effects {
		if a.Visibility == "builtin" && a.ImageURL == "/effects/"+strings.ToLower(a.Name)+".svg" {
			names = append(names, a.Name)
		}
	}
	if strings.Join(names, ",") != "Acid,Cold,Darkness,Fire,Lightning,Necrotic,Radiant" {
		t.Fatalf("builtin effects=%v", names)
	}
}

func TestMapLibrarySortAndRename(t *testing.T) {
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
	dm, campaign, err := store.CreateOwner(ctx, "maplib-"+suffix+"@example.invalid", "DM", "password123", "Maps")
	if err != nil {
		t.Fatal(err)
	}
	other, _, err := store.CreateOwner(ctx, "maplib-other-"+suffix+"@example.invalid", "Other", "password123", "Other")
	if err != nil {
		t.Fatal(err)
	}
	var mapID string
	if err = store.pool.QueryRow(ctx, `INSERT INTO assets (name,kind,owner_account_id,upload_campaign_id,visibility,image_path,mime_type) VALUES ('Zz cellar','map',$1,$2,'shared','x','image/png') RETURNING id::text`, dm.ID, campaign.ID).Scan(&mapID); err != nil {
		t.Fatal(err)
	}
	if _, err = store.pool.Exec(ctx, `INSERT INTO asset_favorites(account_id,asset_id) VALUES($1,$2)`, dm.ID, mapID); err != nil {
		t.Fatal(err)
	}
	maps, err := store.SearchAssets(ctx, dm.ID, campaign.ID, "", "map")
	if err != nil {
		t.Fatal(err)
	}
	if len(maps) < 2 || maps[0].ID != mapID || !maps[0].CanRename || maps[1].CanRename {
		t.Fatalf("favorite must sort first and only own uploads rename: %+v", maps)
	}
	if strings.ToLower(maps[1].Name) > strings.ToLower(maps[2].Name) {
		t.Fatalf("names out of order: %s, %s", maps[1].Name, maps[2].Name)
	}
	a := &app{store: store}
	rename := func(account Account, name string) int {
		session, err := store.CreateSession(ctx, account.ID)
		if err != nil {
			t.Fatal(err)
		}
		req := httptest.NewRequest(http.MethodPatch, "/api/assets/"+mapID, strings.NewReader(fmt.Sprintf(`{"name":%q}`, name)))
		req.Header.Set("Authorization", "Bearer "+session)
		req.SetPathValue("asset", mapID)
		rec := httptest.NewRecorder()
		a.renameAsset(rec, req)
		return rec.Code
	}
	if got := rename(other, "Stolen"); got != http.StatusForbidden {
		t.Fatalf("non-owner rename status=%d, want 403", got)
	}
	if got := rename(dm, strings.Repeat("x", 121)); got != http.StatusBadRequest {
		t.Fatalf("long name status=%d, want 400", got)
	}
	if got := rename(dm, "  Wine cellar "); got != http.StatusNoContent {
		t.Fatalf("owner rename status=%d, want 204", got)
	}
	var name string
	if err = store.pool.QueryRow(ctx, `SELECT name FROM assets WHERE id=$1`, mapID).Scan(&name); err != nil || name != "Wine cellar" {
		t.Fatalf("name=%q err=%v", name, err)
	}
}

func TestUploadUVTTStoresGridAndWalls(t *testing.T) {
	if os.Getenv("PGHOST") == "" {
		t.Skip("set PGHOST and related PG* variables to a migrated test database")
	}
	t.Setenv("ASSET_DIR", t.TempDir())
	ctx := context.Background()
	store, err := NewStore(ctx)
	if err != nil {
		t.Fatal(err)
	}
	defer store.Close()
	dm, campaign, err := store.CreateOwner(ctx, fmt.Sprintf("uvtt-%d@example.invalid", time.Now().UnixNano()), "DM", "password123", "UVTT")
	if err != nil {
		t.Fatal(err)
	}
	session, err := store.CreateSession(ctx, dm.ID)
	if err != nil {
		t.Fatal(err)
	}
	var body bytes.Buffer
	form := multipart.NewWriter(&body)
	part, _ := form.CreateFormFile("file", "two-rooms.dd2vtt")
	_, _ = part.Write([]byte(`{"resolution":{"map_origin":{"x":0,"y":0},"pixels_per_grid":50},"line_of_sight":[[{"x":2,"y":0},{"x":2,"y":4}]],"portals":[{"bounds":[{"x":0,"y":2},{"x":1,"y":2}]}],"image":"` + png1 + `"}`))
	_ = form.WriteField("name", "Two rooms")
	_ = form.WriteField("kind", "map")
	_ = form.Close()
	req := httptest.NewRequest(http.MethodPost, "/api/campaigns/"+campaign.ID+"/assets", &body)
	req.Header.Set("Content-Type", form.FormDataContentType())
	req.Header.Set("Authorization", "Bearer "+session)
	req.SetPathValue("id", campaign.ID)
	rec := httptest.NewRecorder()
	(&app{store: store}).assets(rec, req)
	var out Asset
	if err = json.Unmarshal(rec.Body.Bytes(), &out); rec.Code != 201 || err != nil || out.Walls != 2 || out.GridSize == nil || *out.GridSize != 50 {
		t.Fatalf("upload %d %s", rec.Code, rec.Body)
	}
	_, kind, walls, err := store.ResolveAsset(ctx, campaign.ID, dm.ID, out.ID)
	if err != nil || kind != "map" || len(walls) != 2 || walls[0] != [4]float64{100, 0, 100, 200} {
		t.Fatalf("resolve %s %v %v", kind, walls, err)
	}
	maps, err := store.SearchAssets(ctx, dm.ID, campaign.ID, "", "map")
	if err != nil {
		t.Fatal(err)
	}
	counts := map[string]int{}
	for _, a := range maps {
		counts[a.Name] = a.Walls
	}
	// Builtin walls come from scripts/uvtt-walls.py.
	if counts["Two rooms"] != 2 || counts["Dwarven Forge Cavern"] == 0 || counts["Lich's Tomb"] == 0 || counts["Roadside Inn"] == 0 || counts["Forest Road Ambush"] != 0 {
		t.Fatalf("wall counts %v", counts)
	}
}

func TestAssetVisibilityOwnerOnlyAndPrivateHidden(t *testing.T) {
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
	dm, campaign, err := store.CreateOwner(ctx, "propvis-"+suffix+"@example.invalid", "DM", "password123", "Props")
	if err != nil {
		t.Fatal(err)
	}
	player, err := store.CreateAccount(ctx, "propvis-player-"+suffix+"@example.invalid", "Player")
	if err != nil {
		t.Fatal(err)
	}
	if err = store.AddMembership(ctx, campaign.ID, player.ID, RolePlayer); err != nil {
		t.Fatal(err)
	}
	var propID string
	if err = store.pool.QueryRow(ctx, `INSERT INTO assets (name,kind,owner_account_id,upload_campaign_id,visibility,image_path,mime_type) VALUES ('Barrel','prop',$1,$2,'shared','x','image/png') RETURNING id::text`, dm.ID, campaign.ID).Scan(&propID); err != nil {
		t.Fatal(err)
	}
	a := &app{store: store}
	patch := func(account Account, body string) int {
		session, err := store.CreateSession(ctx, account.ID)
		if err != nil {
			t.Fatal(err)
		}
		req := httptest.NewRequest(http.MethodPatch, "/api/assets/"+propID, strings.NewReader(body))
		req.Header.Set("Authorization", "Bearer "+session)
		req.SetPathValue("asset", propID)
		rec := httptest.NewRecorder()
		a.renameAsset(rec, req)
		return rec.Code
	}
	if got := patch(player, `{"visibility":"private"}`); got != http.StatusForbidden {
		t.Fatalf("non-owner visibility status=%d, want 403", got)
	}
	if got := patch(dm, `{"visibility":"builtin"}`); got != http.StatusBadRequest {
		t.Fatalf("builtin visibility status=%d, want 400", got)
	}
	if got := patch(dm, `{"visibility":"private"}`); got != http.StatusNoContent {
		t.Fatalf("owner visibility status=%d, want 204", got)
	}
	var name, visibility string
	if err = store.pool.QueryRow(ctx, `SELECT name,visibility FROM assets WHERE id=$1`, propID).Scan(&name, &visibility); err != nil || name != "Barrel" || visibility != "private" {
		t.Fatalf("name=%q visibility=%q err=%v", name, visibility, err)
	}
	seen := func(account Account) bool {
		props, err := store.SearchAssets(ctx, account.ID, campaign.ID, "Barrel", "prop")
		if err != nil {
			t.Fatal(err)
		}
		for _, p := range props {
			if p.ID == propID {
				return true
			}
		}
		return false
	}
	if !seen(dm) || seen(player) {
		t.Fatalf("private prop: owner sees=%v, other member sees=%v; want true, false", seen(dm), seen(player))
	}
}
