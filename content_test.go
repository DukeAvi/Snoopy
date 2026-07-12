package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestMultiplePages(t *testing.T) {
	opts := testSite(t)
	writeFile(t, filepath.Join(opts.ContentDir, "notes/first.md"), "# My **first** `note`\r\n\r\n[Home](../index.md#hello)")
	writeFile(t, filepath.Join(opts.ContentDir, ".drafts/secret.md"), "Hidden")
	writeFile(t, filepath.Join(opts.ContentDir, "ignore.txt"), "Not Markdown")
	writeFile(t, opts.TemplatePath, "<title>{{.Title}}</title>{{range .Pages}}<a href=\"{{$.Root}}{{.URL}}\">{{.Title}}</a>{{end}}{{.Content}}")
	if err := build(opts); err != nil {
		t.Fatal(err)
	}
	output, err := os.ReadFile(filepath.Join(opts.OutputDir, "notes/first.html"))
	if err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{"<title>My first note</title>", `href="../index.html#hello"`, `href="../index.html"`} {
		if !strings.Contains(string(output), want) {
			t.Errorf("missing %q in %s", want, output)
		}
	}
	if _, err := os.Stat(filepath.Join(opts.OutputDir, ".drafts/secret.html")); !os.IsNotExist(err) {
		t.Fatal("drafts should not be built")
	}
}

func TestMarkdownLinks(t *testing.T) {
	for input, want := range map[string]string{
		"notes/hello.md?q=go#intro":     "notes/hello.html?q=go#intro",
		"../ABOUT.MD":                   "../ABOUT.html",
		"https://example.com/readme.md": "https://example.com/readme.md",
		"//example.com/readme.md":       "//example.com/readme.md",
		"#intro":                        "#intro",
		"photo.png":                     "photo.png",
	} {
		if got := htmlLink(input); got != want {
			t.Errorf("htmlLink(%q) = %q, want %q", input, got, want)
		}
	}
}

func TestPageTitleFallback(t *testing.T) {
	if got := markdownPage("notes/small-steps.md", []byte("No heading here.")).Title; got != "small steps" {
		t.Fatalf("got title %q", got)
	}
}
