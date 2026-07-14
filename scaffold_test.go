package main

import (
	"bytes"
	"os"
	"path/filepath"
	"testing"
)

func TestStarterBuilds(t *testing.T) {
	dir := filepath.Join(t.TempDir(), "my-site")
	var output bytes.Buffer
	if err := run([]string{"init", dir}, &output, &output); err != nil {
		t.Fatal(err)
	}
	if err := run([]string{"build", "-root", dir}, &output, &output); err != nil {
		t.Fatal(err)
	}
	for _, path := range []string{"index.html", "about.html", "notes/first-build.html", "assets/site.css"} {
		if _, err := os.Stat(filepath.Join(dir, "output", path)); err != nil {
			t.Error(err)
		}
	}
}
func TestInitRefusesExistingFiles(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "keep.txt")
	writeFile(t, path, "still here")
	if err := initSite(dir); err == nil {
		t.Fatal("expected nonempty directory to be rejected")
	}
	if data, err := os.ReadFile(path); err != nil || string(data) != "still here" {
		t.Fatalf("existing file changed: %q, %v", data, err)
	}
}
func TestInitEmptyDirectory(t *testing.T) {
	if err := initSite(t.TempDir()); err != nil {
		t.Fatal(err)
	}
}
