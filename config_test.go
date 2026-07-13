package main

import (
	"path/filepath"
	"testing"
)

func TestSiteConfig(t *testing.T) {
	path := filepath.Join(t.TempDir(), "snoopy.json")
	writeFile(t, path, `{"title":"My notebook","base_url":"https://example.com/blog/"}`)
	site, err := loadSite(path, true)
	if err != nil {
		t.Fatal(err)
	}
	if site.Title != "My notebook" || site.Language != "en" {
		t.Fatalf("unexpected site: %+v", site)
	}
	if got := canonicalURL(site.BaseURL, "notes/hello world.html"); got != "https://example.com/blog/notes/hello%20world.html" {
		t.Fatalf("unexpected canonical URL: %s", got)
	}
}

func TestInvalidConfig(t *testing.T) {
	for _, input := range []string{
		`{"titel":"typo"}`, `{"title":""}`, `{"language":""}`, `{} {}`,
		`{"base_url":"javascript:alert(1)"}`, `{"base_url":"https://example.com/?q=go"}`,
		`{"title":42}`, `not json`, `null`,
	} {
		t.Run(input, func(t *testing.T) {
			path := filepath.Join(t.TempDir(), "snoopy.json")
			writeFile(t, path, input)
			if _, err := loadSite(path, true); err == nil {
				t.Fatal("expected invalid config to fail")
			}
		})
	}
}

func TestOptionalConfig(t *testing.T) {
	path := filepath.Join(t.TempDir(), "missing.json")
	if _, err := loadSite(path, false); err != nil {
		t.Fatal(err)
	}
	if _, err := loadSite(path, true); err == nil {
		t.Fatal("explicit missing config should fail")
	}
}
