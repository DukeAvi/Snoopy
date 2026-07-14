package main

import (
	"bytes"
	"fmt"
	"html/template"
)

type buildOptions struct {
	ContentDir    string
	TemplatePath  string
	OutputDir     string
	ConfigPath    string
	RequireConfig bool
	AssetsDir     string
	Addr          string
}

func defaultOptions() buildOptions {
	return buildOptions{
		ContentDir:   "content",
		TemplatePath: "templates/default.html",
		OutputDir:    "output",
		ConfigPath:   "snoopy.json",
		AssetsDir:    "assets",
		Addr:         "127.0.0.1:8080",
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
	var rendered []renderedPage
	// A broken page should not leave the rest of the site half-written.
	for _, p := range pages {
		p.Pages = links
		p.Site = site
		p.CanonicalURL = canonicalURL(site.BaseURL, p.path)
		var buf bytes.Buffer
		if err := tmpl.Execute(&buf, p); err != nil {
			return fmt.Errorf("render page %s: %w", p.URL, err)
		}
		rendered = append(rendered, renderedPage{path: p.path, html: buf.Bytes()})
	}
	return writeOutput(opts, rendered)
}
