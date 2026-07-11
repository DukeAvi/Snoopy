package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func writeFile(t *testing.T, path, content string) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(content), 0644); err != nil {
		t.Fatal(err)
	}
}

func testSite(t *testing.T) buildOptions {
	t.Helper()
	root := t.TempDir()
	opts := buildOptions{
		ContentDir:   filepath.Join(root, "content"),
		TemplatePath: filepath.Join(root, "templates/default.html"),
		OutputDir:    filepath.Join(root, "output"),
	}
	writeFile(t, filepath.Join(opts.ContentDir, "index.md"), "# Hello\n\nA little **site**.\n")
	writeFile(t, opts.TemplatePath, "<main>{{.Content}}</main>")
	return opts
}

func TestBuild(t *testing.T) {
	opts := testSite(t)
	if err := build(opts); err != nil {
		t.Fatal(err)
	}
	output, err := os.ReadFile(filepath.Join(opts.OutputDir, "index.html"))
	if err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{`<h1 id="hello">Hello</h1>`, "<strong>site</strong>"} {
		if !strings.Contains(string(output), want) {
			t.Errorf("output missing %q: %s", want, output)
		}
	}
}

func TestBuildErrors(t *testing.T) {
	for _, tc := range []struct {
		name   string
		change func(*testing.T, buildOptions)
		want   string
	}{
		{"missing content", func(t *testing.T, o buildOptions) {
			if err := os.RemoveAll(o.ContentDir); err != nil {
				t.Fatal(err)
			}
		}, "read content"},
		{"bad template", func(t *testing.T, o buildOptions) {
			writeFile(t, o.TemplatePath, "{{")
		}, "load template"},
		{"render error", func(t *testing.T, o buildOptions) {
			writeFile(t, o.TemplatePath, "{{.DoesNotExist}}")
		}, "render page"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			opts := testSite(t)
			output := filepath.Join(opts.OutputDir, "index.html")
			writeFile(t, output, "old page")
			tc.change(t, opts)
			if err := build(opts); err == nil || !strings.Contains(err.Error(), tc.want) {
				t.Fatalf("got %v, want error containing %q", err, tc.want)
			}
			got, err := os.ReadFile(output)
			if err != nil || string(got) != "old page" {
				t.Fatalf("failed build changed old output: %q, %v", got, err)
			}
		})
	}
}
