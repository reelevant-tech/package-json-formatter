package main

import (
	"os"
	"path/filepath"
	"slices"
	"testing"

	"package-json-formatter/internal/config"
)

func TestTargetsRecursiveKeepsExplicitSymlinkForValidation(t *testing.T) {
	repo := t.TempDir()
	outside := t.TempDir()
	target := filepath.Join(outside, "package.json")
	writeMainTestFile(t, target, []byte(`{"name":"outside"}`))

	pkgDir := filepath.Join(repo, "pkg")
	if err := os.MkdirAll(pkgDir, 0o755); err != nil {
		t.Fatal(err)
	}
	link := filepath.Join(pkgDir, "package.json")
	if err := os.Symlink(target, link); err != nil {
		t.Fatal(err)
	}
	writeMainTestFile(t, filepath.Join(pkgDir, "other", "package.json"), []byte(`{"name":"other"}`))

	paths, err := targetsRecursive([]string{link}, config.Default())
	if err != nil {
		t.Fatal(err)
	}
	if !slices.Contains(paths, link) {
		t.Fatalf("explicit symlink missing from %v", paths)
	}
}
