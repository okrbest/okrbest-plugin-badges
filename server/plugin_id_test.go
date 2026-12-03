package main

import "testing"

// The fork must keep its own plugin ID. An upstream sync or a manifest
// regeneration that restores the upstream ID should fail here.
func TestManifestID(t *testing.T) {
	const want = "com.okrbest.badges"
	if manifest.Id != want {
		t.Fatalf("manifest.Id = %q, want %q", manifest.Id, want)
	}
}
