package detect

import (
	"encoding/json"
	"os"
	"path/filepath"
	"testing"
)

// fixtureDir returns an absolute path to a test fixture directory under testdata/frameworks/.
// Tests run from the package directory (internal/detect/), so fixtures are two levels up.
func fixtureDir(name string) string {
	return filepath.Join("..", "..", "testdata", "frameworks", name)
}

// TestDetect is a table-driven test covering all supported frameworks + Unknown.
func TestDetect(t *testing.T) {
	cases := []struct {
		name    string
		fixture string
		want    Framework
	}{
		{"react", "react", React},
		{"vue", "vue", Vue},
		{"electron", "electron", Electron},
		{"tauri", "tauri", Tauri},
		{"wails", "wails", Wails},
		{"flutter", "flutter", Flutter},
		{"swiftui", "swiftui", SwiftUI},
		{"plain-html", "plain-html", PlainHTML},
		{"unknown", "", Unknown}, // handled separately below using t.TempDir()
	}

	for _, tc := range cases {
		tc := tc
		t.Run(tc.name, func(t *testing.T) {
			var dir string
			if tc.fixture == "" {
				dir = t.TempDir() // empty directory -> Unknown
			} else {
				dir = fixtureDir(tc.fixture)
			}

			got := Detect(dir)
			if got.Framework != tc.want {
				t.Errorf("Detect(%q) = %v, want %v", dir, got.Framework, tc.want)
			}
			// For non-unknown cases, verify Markers is non-empty
			if tc.want != Unknown && len(got.Markers) == 0 {
				t.Errorf("Detect(%q) returned empty Markers for %v", dir, tc.want)
			}
		})
	}
}

// TestDetectReactMarkerContainsPackageJSON verifies the React detection sets Markers to ["package.json"]
func TestDetectReactMarkerContainsPackageJSON(t *testing.T) {
	got := Detect(fixtureDir("react"))
	if got.Framework != React {
		t.Fatalf("expected React, got %v", got.Framework)
	}
	found := false
	for _, m := range got.Markers {
		if m == "package.json" {
			found = true
			break
		}
	}
	if !found {
		t.Errorf("Markers = %v, expected to contain package.json", got.Markers)
	}
}

// TestDetectElectronOverReact verifies that when package.json contains both electron and react,
// Electron wins (more specific framework takes precedence).
func TestDetectElectronOverReact(t *testing.T) {
	tmp := t.TempDir()

	// Create a package.json with both electron and react dependencies
	pkg := map[string]interface{}{
		"name": "electron-react-app",
		"dependencies": map[string]interface{}{
			"electron":  "^28.0.0",
			"react":     "^18.0.0",
			"react-dom": "^18.0.0",
		},
	}
	data, err := json.Marshal(pkg)
	if err != nil {
		t.Fatalf("json.Marshal: %v", err)
	}
	if err := os.WriteFile(filepath.Join(tmp, "package.json"), data, 0644); err != nil {
		t.Fatalf("WriteFile: %v", err)
	}

	got := Detect(tmp)
	if got.Framework != Electron {
		t.Errorf("expected Electron to win over React, got %v", got.Framework)
	}
}
