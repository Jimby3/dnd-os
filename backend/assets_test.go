package main

import "testing"

func TestAssetUploadSizeLimit(t *testing.T) {
	if !validAssetSize(1) || !validAssetSize(maxAssetSize) {
		t.Fatal("valid asset size rejected")
	}
	if validAssetSize(0) || validAssetSize(maxAssetSize+1) {
		t.Fatal("invalid asset size accepted")
	}
}
