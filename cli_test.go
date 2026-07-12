package main

import (
	"bytes"
	"path/filepath"
	"strings"
	"testing"
)

func TestCLI(t *testing.T) {
	opts := testSite(t)
	var stdout, stderr bytes.Buffer
	err := run([]string{"build", "-root", filepath.Dir(opts.ContentDir)}, &stdout, &stderr)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(stdout.String(), "Built site") {
		t.Fatalf("missing build summary: %s", &stdout)
	}
}

func TestCLIUsage(t *testing.T) {
	for _, args := range [][]string{{"help"}, {"-help"}, {"build", "-help"}} {
		var output bytes.Buffer
		if err := run(args, &output, &output); err != nil || output.Len() == 0 {
			t.Errorf("%v: output %q, error %v", args, &output, err)
		}
	}
	for _, args := range [][]string{{"oops"}, {"-wat"}, {"build", "extra"}} {
		var output bytes.Buffer
		if err := run(args, &output, &output); err == nil {
			t.Errorf("%v: expected an error", args)
		}
	}
}

func TestOutputCannotOverlapSources(t *testing.T) {
	for _, output := range []string{".", "content", "content/public", "templates", "templates/default.html"} {
		t.Run(output, func(t *testing.T) {
			if _, err := parseBuildOptions([]string{"-output", output}, &bytes.Buffer{}); err == nil {
				t.Fatal("expected overlapping output to be rejected")
			}
		})
	}
}
