package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestRebuildCopiesAssetsAndRemovesOldPages(t *testing.T) {
	opts := testSite(t)
	opts.AssetsDir = filepath.Join(filepath.Dir(opts.ContentDir), "assets")
	writeFile(t, filepath.Join(opts.AssetsDir, "css/site.css"), "body { color: teal; }")
	writeFile(t, filepath.Join(opts.ContentDir, "old.md"), "# Old")
	if err := build(opts); err != nil {
		t.Fatal(err)
	}
	if err := os.Remove(filepath.Join(opts.ContentDir, "old.md")); err != nil {
		t.Fatal(err)
	}
	if err := build(opts); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(filepath.Join(opts.OutputDir, "old.html")); !os.IsNotExist(err) {
		t.Fatal("stale page survived rebuild")
	}
	css, err := os.ReadFile(filepath.Join(opts.OutputDir, "assets/css/site.css"))
	if err != nil || !strings.Contains(string(css), "teal") {
		t.Fatalf("missing asset: %s, %v", css, err)
	}
}

func TestOutputLeavesUnrelatedFilesAlone(t *testing.T) {
	opts := testSite(t)
	path := filepath.Join(opts.OutputDir, "important.txt")
	writeFile(t, path, "keep me")
	if err := build(opts); err == nil {
		t.Fatal("expected unowned output to be rejected")
	}
	if data, err := os.ReadFile(path); err != nil || string(data) != "keep me" {
		t.Fatalf("unrelated file changed: %q, %v", data, err)
	}
}

func TestAssetFailureKeepsPreviousBuild(t *testing.T) {
	opts := testSite(t)
	if err := build(opts); err != nil {
		t.Fatal(err)
	}
	opts.AssetsDir = filepath.Join(filepath.Dir(opts.ContentDir), "assets")
	writeFile(t, filepath.Join(opts.AssetsDir, "index.html"), "asset")
	writeFile(t, filepath.Join(opts.ContentDir, "assets/index.md"), "# Collision")
	if err := build(opts); err == nil {
		t.Fatal("expected asset collision to fail")
	}
	if _, err := os.Stat(filepath.Join(opts.OutputDir, "index.html")); err != nil {
		t.Fatal("last good build disappeared", err)
	}
}

func TestOutputCannotFollowSourceSymlinks(t *testing.T) {
	opts := testSite(t)
	alias := filepath.Join(filepath.Dir(opts.ContentDir), "alias")
	if err := os.Symlink(opts.ContentDir, alias); err != nil {
		t.Skip("symlinks unavailable:", err)
	}
	opts.OutputDir = filepath.Join(alias, "output")
	if err := build(opts); err == nil {
		t.Fatal("output inside a symlink to content should be rejected")
	}
}
