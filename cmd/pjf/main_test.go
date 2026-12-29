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

func TestWritePackageJSONPreservesPermissions(t *testing.T) {
	path := filepath.Join(t.TempDir(), "package.json")
	writeMainTestFile(t, path, []byte(`{"name":"private"}`))
	if err := os.Chmod(path, 0o600); err != nil {
		t.Fatal(err)
	}
	before, err := os.Stat(path)
	if err != nil {
		t.Fatal(err)
	}

	replacement := []byte("{\n  \"name\": \"private\"\n}\n")
	if err := writePackageJSON(path, replacement); err != nil {
		t.Fatal(err)
	}
	st, err := os.Stat(path)
	if err != nil {
		t.Fatal(err)
	}
	if st.Mode().Perm() != 0o600 {
		t.Fatalf("got mode %v", st.Mode().Perm())
	}
	if !os.SameFile(before, st) {
		t.Fatal("expected package.json to be updated in place")
	}
}

func TestWritePackageJSONRejectsReadOnlyFile(t *testing.T) {
	path := filepath.Join(t.TempDir(), "package.json")
	original := []byte(`{"name":"readonly"}`)
	writeMainTestFile(t, path, original)
	if err := os.Chmod(path, 0o444); err != nil {
		t.Fatal(err)
	}

	if err := writePackageJSON(path, []byte("{\n  \"name\": \"changed\"\n}\n")); err == nil {
		t.Fatal("expected a permission error")
	}
	got, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if string(got) != string(original) {
		t.Fatalf("read-only file changed: got %s", got)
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
