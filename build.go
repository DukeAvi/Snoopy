package main

import (
	"bytes"
	"fmt"
	"html/template"
	"os"
	"path/filepath"
)

type buildOptions struct {
	ContentDir    string
	TemplatePath  string
	OutputDir     string
	ConfigPath    string
	RequireConfig bool
}

func defaultOptions() buildOptions {
	return buildOptions{
		ContentDir:   "content",
		TemplatePath: "templates/default.html",
		OutputDir:    "output",
		ConfigPath:   "snoopy.json",
	}
}

func build(opts buildOptions) error {
	if err := validatePaths(opts); err != nil {
		return err
	}
	site, err := loadSite(opts.ConfigPath, opts.RequireConfig)
	if err != nil {
		return err
	}
	pages, err := readPages(opts.ContentDir)
	if err != nil {
		return err
	}
	tmpl, err := template.ParseFiles(opts.TemplatePath)
	if err != nil {
		return fmt.Errorf("load template: %w", err)
	}

	var links []pageLink
	for _, p := range pages {
		links = append(links, pageLink{Title: p.Title, URL: p.URL})
	}
	type renderedPage struct {
		path string
		html []byte
	}
	var rendered []renderedPage
	// A broken page should not leave the rest of the site half-written.
	for _, p := range pages {
		p.Pages = links
		p.Site = site
		p.CanonicalURL = canonicalURL(site.BaseURL, p.URL)
		var buf bytes.Buffer
		if err := tmpl.Execute(&buf, p); err != nil {
			return fmt.Errorf("render page %s: %w", p.URL, err)
		}
		rendered = append(rendered, renderedPage{path: p.URL, html: buf.Bytes()})
	}
	for _, p := range rendered {
		path := filepath.Join(opts.OutputDir, filepath.FromSlash(p.path))
		if err := os.MkdirAll(filepath.Dir(path), 0755); err != nil {
			return fmt.Errorf("create output directory: %w", err)
		}
		if err := os.WriteFile(path, p.html, 0644); err != nil {
			return fmt.Errorf("write page %s: %w", p.path, err)
		}
	}
	return nil
}
