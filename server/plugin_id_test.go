package main

import (
	"testing"

	"github.com/larkox/mattermost-plugin-badges/badgesmodel"
)

// The fork must keep its own plugin ID. An upstream sync or a manifest
// regeneration that restores the upstream ID should fail here.
func TestManifestID(t *testing.T) {
	const want = "com.okrbest.badges"
	if manifest.Id != want {
		t.Fatalf("manifest.Id = %q, want %q", manifest.Id, want)
	}
}

// Other plugins build badge API URLs from badgesmodel constants. If
// PluginPath drifts from the manifest ID, their calls reach no plugin.
func TestPluginPathMatchesManifest(t *testing.T) {
	if badgesmodel.PluginPath != "/"+manifest.Id {
		t.Fatalf("badgesmodel.PluginPath = %q, want %q", badgesmodel.PluginPath, "/"+manifest.Id)
	}

	tests := []struct {
		name string
		got  string
		want string
	}{
		{"ensure", badgesmodel.PluginPath + badgesmodel.PluginAPIPath + badgesmodel.PluginAPIPathEnsure, "/com.okrbest.badges/papi/v1/ensure"},
		{"grant", badgesmodel.PluginPath + badgesmodel.PluginAPIPath + badgesmodel.PluginAPIPathGrant, "/com.okrbest.badges/papi/v1/grant"},
		{"badge-count", badgesmodel.PluginPath + badgesmodel.PluginAPIPath + badgesmodel.PluginAPIPathBadgeCount, "/com.okrbest.badges/papi/v1/badge-count"},
	}
	for _, tt := range tests {
		if tt.got != tt.want {
			t.Errorf("%s URL = %q, want %q", tt.name, tt.got, tt.want)
		}
	}
}
