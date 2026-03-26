// Package detect identifies the UI framework used in a project directory
// by inspecting well-known filesystem markers without walking the full tree.
package detect

import (
	"encoding/json"
	"os"
	"path/filepath"
)

// Framework is the detected UI framework type.
type Framework string

const (
	React     Framework = "React"
	Vue       Framework = "Vue"
	Electron  Framework = "Electron"
	Tauri     Framework = "Tauri"
	Wails     Framework = "Wails"
	Flutter   Framework = "Flutter"
	SwiftUI   Framework = "SwiftUI"
	PlainHTML Framework = "Plain HTML"
	Unknown   Framework = "Unknown"
)

// DetectionResult holds the detected framework and the marker files that triggered detection.
type DetectionResult struct {
	Framework Framework
	Markers   []string // which files triggered the detection
}

// Detect inspects dir and returns the detected UI framework.
// Detection order (most specific first):
//  1. Tauri (tauri.conf.json or src-tauri/tauri.conf.json)
//  2. Wails (wails.json)
//  3. Flutter (pubspec.yaml)
//  4. SwiftUI (*.xcodeproj directory)
//  5. package.json — Electron > React > Vue (by specificity)
//  6. Plain HTML (index.html with no package.json)
//  7. Unknown
//
// Only checks project root and one level deep (src-tauri/). Does not walk the entire tree.
func Detect(dir string) DetectionResult {
	// Tauri — check root and src-tauri/ subdirectory
	if exists(dir, "tauri.conf.json") {
		return DetectionResult{Framework: Tauri, Markers: []string{"tauri.conf.json"}}
	}
	if exists(dir, filepath.Join("src-tauri", "tauri.conf.json")) {
		return DetectionResult{Framework: Tauri, Markers: []string{"src-tauri/tauri.conf.json"}}
	}

	// Wails
	if exists(dir, "wails.json") {
		return DetectionResult{Framework: Wails, Markers: []string{"wails.json"}}
	}

	// Flutter
	if exists(dir, "pubspec.yaml") {
		return DetectionResult{Framework: Flutter, Markers: []string{"pubspec.yaml"}}
	}

	// SwiftUI — check for *.xcodeproj directory at root
	if xcodeproj := findXcodeproj(dir); xcodeproj != "" {
		return DetectionResult{Framework: SwiftUI, Markers: []string{xcodeproj}}
	}

	// Node/web — read package.json and inspect dependencies
	if pkgJSON, err := readPackageJSON(dir); err == nil {
		// Electron is more specific than React (Electron apps often include React)
		if hasDep(pkgJSON, "electron") {
			return DetectionResult{Framework: Electron, Markers: []string{"package.json"}}
		}
		if hasDep(pkgJSON, "react") || hasDep(pkgJSON, "react-dom") {
			return DetectionResult{Framework: React, Markers: []string{"package.json"}}
		}
		if hasDep(pkgJSON, "vue") {
			return DetectionResult{Framework: Vue, Markers: []string{"package.json"}}
		}
	}

	// Plain HTML fallback — only if no package.json present
	if exists(dir, "index.html") && !exists(dir, "package.json") {
		return DetectionResult{Framework: PlainHTML, Markers: []string{"index.html"}}
	}

	return DetectionResult{Framework: Unknown}
}

// exists returns true if a file or directory at filepath.Join(dir, name) exists.
func exists(dir, name string) bool {
	_, err := os.Stat(filepath.Join(dir, name))
	return err == nil
}

// readPackageJSON reads and parses the package.json in dir.
func readPackageJSON(dir string) (map[string]interface{}, error) {
	data, err := os.ReadFile(filepath.Join(dir, "package.json"))
	if err != nil {
		return nil, err
	}
	var pkg map[string]interface{}
	if err := json.Unmarshal(data, &pkg); err != nil {
		return nil, err
	}
	return pkg, nil
}

// hasDep checks both "dependencies" and "devDependencies" in a parsed package.json
// for the presence of the given package name.
func hasDep(pkg map[string]interface{}, name string) bool {
	for _, key := range []string{"dependencies", "devDependencies"} {
		if deps, ok := pkg[key].(map[string]interface{}); ok {
			if _, found := deps[name]; found {
				return true
			}
		}
	}
	return false
}

// findXcodeproj returns the basename of the first *.xcodeproj directory found at root,
// or empty string if none found.
func findXcodeproj(dir string) string {
	matches, err := filepath.Glob(filepath.Join(dir, "*.xcodeproj"))
	if err != nil || len(matches) == 0 {
		return ""
	}
	return filepath.Base(matches[0])
}
