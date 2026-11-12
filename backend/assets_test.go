package main

import "testing"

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
