package main

import (
	"context"
	"fmt"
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
