package main

import (
	"bytes"
	"fmt"
	"html/template"
	"os"
	"path/filepath"

	"github.com/gomarkdown/markdown"
	"github.com/gomarkdown/markdown/parser"
)

type buildOptions struct {
	ContentDir   string
	TemplatePath string
	OutputDir    string
}

func defaultOptions() buildOptions {
	return buildOptions{
		ContentDir:   "content",
		TemplatePath: "templates/default.html",
		OutputDir:    "output",
	}
}

func build(opts buildOptions) error {
	source := filepath.Join(opts.ContentDir, "index.md")
	content, err := os.ReadFile(source)
	if err != nil {
		return fmt.Errorf("read content %s: %w", source, err)
	}
	tmpl, err := template.ParseFiles(opts.TemplatePath)
	if err != nil {
		return fmt.Errorf("load template: %w", err)
	}

	mdParser := parser.NewWithExtensions(parser.CommonExtensions | parser.AutoHeadingIDs)
	page := struct{ Content template.HTML }{
		// Markdown belongs to the site's author, so embedded HTML is allowed.
		Content: template.HTML(markdown.ToHTML(content, mdParser, nil)),
	}

	// Finish rendering before touching an existing page.
	var rendered bytes.Buffer
	if err := tmpl.Execute(&rendered, page); err != nil {
		return fmt.Errorf("render page: %w", err)
	}
	if err := os.MkdirAll(opts.OutputDir, 0755); err != nil {
		return fmt.Errorf("create output directory: %w", err)
	}
	if err := os.WriteFile(filepath.Join(opts.OutputDir, "index.html"), rendered.Bytes(), 0644); err != nil {
		return fmt.Errorf("write page: %w", err)
	}
	return nil
}
