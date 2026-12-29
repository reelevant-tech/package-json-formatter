package config

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestPackageJSONRel_RelativePackagePath(t *testing.T) {
	wd := t.TempDir()
	pkgRel := filepath.Join("packages", "transformations", "package.json")
	got, err := packageJSONRel(pkgRel, wd, wd)
	if err != nil {
		t.Fatal(err)
	}
	want := "packages/transformations/package.json"
	if got != want {
		t.Fatalf("got %q want %q", got, want)
	}
}

func TestPackageJSONRel_RelativeAnchorDot(t *testing.T) {
	wd := t.TempDir()
	pkgRel := filepath.Join("packages", "a", "package.json")
	got, err := packageJSONRel(pkgRel, ".", wd)
	if err != nil {
		t.Fatal(err)
	}
	want := "packages/a/package.json"
	if got != want {
		t.Fatalf("got %q want %q", got, want)
	}
}

func TestValidatePackageJSONPath_AcceptsRegularFileInsideAnchor(t *testing.T) {
	wd := t.TempDir()
	pkg := filepath.Join(wd, "packages", "a", "package.json")
	writePathTestFile(t, pkg, `{"name":"a"}`)

	if _, err := ValidatePackageJSONPath(pkg, wd, wd); err != nil {
		t.Fatal(err)
	}
}

func TestValidatePackageJSONPath_RejectsSymlink(t *testing.T) {
	wd := t.TempDir()
	outside := t.TempDir()
	target := filepath.Join(outside, "package.json")
	writePathTestFile(t, target, `{"name":"outside"}`)
	linkDir := filepath.Join(wd, "packages", "a")
	if err := os.MkdirAll(linkDir, 0o755); err != nil {
		t.Fatal(err)
	}
	link := filepath.Join(linkDir, "package.json")
	if err := os.Symlink(target, link); err != nil {
		t.Fatal(err)
	}

	_, err := ValidatePackageJSONPath(link, wd, wd)
	if err == nil || !strings.Contains(err.Error(), "symbolic link") {
		t.Fatalf("got %v", err)
	}
}

func TestValidatePackageJSONPath_RejectsResolvedPathOutsideAnchor(t *testing.T) {
	wd := t.TempDir()
	outside := t.TempDir()
	target := filepath.Join(outside, "package.json")
	writePathTestFile(t, target, `{"name":"outside"}`)
	if err := os.Symlink(outside, filepath.Join(wd, "linked-dir")); err != nil {
		t.Fatal(err)
	}

	_, err := ValidatePackageJSONPath(filepath.Join(wd, "linked-dir", "package.json"), wd, wd)
	if err == nil || !strings.Contains(err.Error(), "must resolve under config directory") {
		t.Fatalf("got %v", err)
	}
}

func writePathTestFile(t *testing.T, path string, body string) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatal(err)
	}
	//nolint:gosec // G306: test fixtures mimic normal package.json permissions
	if err := os.WriteFile(path, []byte(body), 0o644); err != nil {
		t.Fatal(err)
	}
}

func TestScriptMergeFor_RelativePackageMatchesPatterns(t *testing.T) {
	wd := t.TempDir()
	pkgRel := filepath.Join("packages", "app", "package.json")
	c := Config{
		Scripts: map[string]string{"build": "tsc"},
		ScriptsFiles: []ScriptsFileRule{
			{Path: "packages/app/package.json", Scripts: map[string]string{"test": "vitest"}},
		},
	}
	sm, err := c.ScriptMergeFor(pkgRel, wd, wd)
	if err != nil {
		t.Fatal(err)
	}
	if sm.Skip {
		t.Fatal("expected not skipped")
	}
	if sm.Overrides["build"] != "tsc" || sm.Overrides["test"] != "vitest" {
		t.Fatalf("overrides: %#v", sm.Overrides)
	}
}
