// Package distribution contains tests that validate plugin distribution artifacts.
package distribution

import (
	"encoding/json"
	"path/filepath"
	"strings"
	"testing"
)

// TestPluginIdentityConsistency verifies that .claude-plugin/ files use the
// canonical scottkw GitHub owner, not kencrema. Prevents identity drift (PLUG-02, PLUG-04).
func TestPluginIdentityConsistency(t *testing.T) {
	root := repoRoot(t)

	// --- plugin.json assertions ---
	pluginJSON := readFile(t, filepath.Join(root, ".claude-plugin", "plugin.json"))

	assertContains(t, pluginJSON, "scottkw", "plugin.json PLUG-02: must contain scottkw owner")
	assertNotContains(t, pluginJSON, "kencrema", "plugin.json PLUG-02: must NOT contain kencrema")

	// --- marketplace.json assertions ---
	marketplaceJSON := readFile(t, filepath.Join(root, ".claude-plugin", "marketplace.json"))

	assertContains(t, marketplaceJSON, "scottkw/ui-audit-skill", "marketplace.json PLUG-04: must contain scottkw/ui-audit-skill repo")
	assertNotContains(t, marketplaceJSON, "kencrema", "marketplace.json PLUG-04: must NOT contain kencrema")

	// --- SHA format assertion ---
	var catalog struct {
		Plugins []struct {
			Source struct {
				SHA string `json:"sha"`
			} `json:"source"`
		} `json:"plugins"`
	}
	if err := json.Unmarshal([]byte(marketplaceJSON), &catalog); err != nil {
		t.Fatalf("marketplace.json: failed to parse JSON: %v", err)
	}
	if len(catalog.Plugins) == 0 {
		t.Fatalf("marketplace.json: plugins array is empty")
	}
	sha := catalog.Plugins[0].Source.SHA
	if len(sha) != 40 {
		t.Errorf("marketplace.json PLUG-04: SHA must be exactly 40 characters, got %d (%q)", len(sha), sha)
	}
	for _, ch := range sha {
		if !strings.ContainsRune("0123456789abcdef", ch) {
			t.Errorf("marketplace.json PLUG-04: SHA contains non-hex character %q in %q", ch, sha)
			break
		}
	}
}
