package main

import (
	"os"
	"path/filepath"
	"slices"
	"testing"

	"package-json-formatter/internal/config"
)

func TestTargetsRecursiveDescendsThroughExplicitParentsSymlink(t *testing.T) {
	repo := t.TempDir()
	realDir := filepath.Join(repo, "real")
	writeMainTestFile(t, filepath.Join(realDir, "package.json"), []byte(`{"name":"root"}`))
	writeMainTestFile(t, filepath.Join(realDir, "nested", "package.json"), []byte(`{"name":"nested"}`))
	if err := os.Symlink(realDir, filepath.Join(repo, "linked")); err != nil {
		t.Fatal(err)
	}

	paths, err := targetsRecursive([]string{filepath.Join(repo, "linked", "package.json")}, config.Default())
	if err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{
		filepath.Join(repo, "linked", "package.json"),
		filepath.Join(repo, "linked", "nested", "package.json"),
	} {
		if !slices.Contains(paths, want) {
			t.Fatalf("%s missing from %v", want, paths)
		}
	}
}

func TestTargetsRecursiveDescendsThroughDirectorySymlink(t *testing.T) {
	repo := t.TempDir()
	realDir := filepath.Join(repo, "real")
	writeMainTestFile(t, filepath.Join(realDir, "nested", "package.json"), []byte(`{"name":"nested"}`))
	linkedDir := filepath.Join(repo, "linked")
	if err := os.Symlink(realDir, linkedDir); err != nil {
		t.Fatal(err)
	}

	paths, err := targetsRecursive([]string{linkedDir}, config.Default())
	if err != nil {
		t.Fatal(err)
	}
	want := filepath.Join(linkedDir, "nested", "package.json")
	if !slices.Contains(paths, want) {
		t.Fatalf("%s missing from %v", want, paths)
	}
}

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
