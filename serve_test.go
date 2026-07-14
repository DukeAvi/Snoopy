package main

import (
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestPreview(t *testing.T) {
	dir := filepath.Join(t.TempDir(), "site")
	if err := initSite(dir); err != nil {
		t.Fatal(err)
	}
	opts, err := parseBuildOptions([]string{"-root", dir}, os.Stderr)
	if err != nil {
		t.Fatal(err)
	}
	if err := build(opts); err != nil {
		t.Fatal(err)
	}
	if err := os.Mkdir(filepath.Join(opts.OutputDir, "empty"), 0755); err != nil {
		t.Fatal(err)
	}
	handler := previewHandler(opts.OutputDir)
	for _, tc := range []struct {
		path   string
		status int
		text   string
	}{
		{"/", 200, `<article class="prose">`},
		{"/notes/first-build.html", 200, `<article class="prose">`},
		{"/assets/site.css", 200, "body"},
		{"/missing.html", 404, ""},
		{"/.snoopy-output", 404, ""},
		{"/empty/", 404, ""},
	} {
		t.Run(tc.path, func(t *testing.T) {
			response := httptest.NewRecorder()
			handler.ServeHTTP(response, httptest.NewRequest(http.MethodGet, tc.path, nil))
			if response.Code != tc.status || !strings.Contains(response.Body.String(), tc.text) {
				t.Fatalf("got %d: %s", response.Code, response.Body)
			}
			if tc.status == 200 && response.Header().Get("Cache-Control") != "no-store" {
				t.Error("preview should disable caching")
			}
		})
	}
}
