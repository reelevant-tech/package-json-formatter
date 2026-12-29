package main

import (
	"os"
	"path/filepath"
	"testing"

	"package-json-formatter/internal/config"
	"package-json-formatter/internal/pjfcli"
)

func TestProcessPathRejectsSymlinkedPackageJSON(t *testing.T) {
	repo := t.TempDir()
	outside := t.TempDir()
	target := filepath.Join(outside, "package.json")
	original := []byte(`{"name":"outside"}`)
	writeMainTestFile(t, target, original)

	linkDir := filepath.Join(repo, "pkg")
	if err := os.MkdirAll(linkDir, 0o755); err != nil {
		t.Fatal(err)
	}
	link := filepath.Join(linkDir, "package.json")
	if err := os.Symlink(target, link); err != nil {
		t.Fatal(err)
	}

	if ok := processPath(link, true, config.Default(), repo, repo, pjfcli.New(repo)); ok {
		t.Fatal("expected processPath to reject the symlink")
	}
	got, err := os.ReadFile(target)
	if err != nil {
		t.Fatal(err)
	}
	if string(got) != string(original) {
		t.Fatalf("outside target changed: got %s", got)
	}
}

func TestWritePackageJSONAtomicDoesNotFollowSymlink(t *testing.T) {
	repo := t.TempDir()
	outside := t.TempDir()
	target := filepath.Join(outside, "package.json")
	original := []byte(`{"name":"outside"}`)
	writeMainTestFile(t, target, original)

	link := filepath.Join(repo, "package.json")
	if err := os.Symlink(target, link); err != nil {
		t.Fatal(err)
	}
	replacement := []byte("{\n  \"name\": \"replacement\"\n}\n")
	if err := writePackageJSONAtomic(link, replacement); err != nil {
		t.Fatal(err)
	}

	got, err := os.ReadFile(target)
	if err != nil {
		t.Fatal(err)
	}
	if string(got) != string(original) {
		t.Fatalf("outside target changed: got %s", got)
	}
	st, err := os.Lstat(link)
	if err != nil {
		t.Fatal(err)
	}
	if !st.Mode().IsRegular() || st.Mode()&os.ModeSymlink != 0 {
		t.Fatalf("expected symlink to be replaced by a regular file, mode %v", st.Mode())
	}
}

func writeMainTestFile(t *testing.T, path string, body []byte) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatal(err)
	}
	//nolint:gosec // G306: test fixtures mimic normal package.json permissions
	if err := os.WriteFile(path, body, 0o644); err != nil {
		t.Fatal(err)
	}
}
