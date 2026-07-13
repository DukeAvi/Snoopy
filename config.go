package main

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/url"
	"os"
	"strings"
)

type siteConfig struct {
	Title       string `json:"title"`
	Description string `json:"description"`
	Author      string `json:"author"`
	Language    string `json:"language"`
	BaseURL     string `json:"base_url"`
}

func loadSite(path string, required bool) (siteConfig, error) {
	site := siteConfig{Title: "Snoopy", Description: "A small corner of the internet.", Language: "en"}
	if path == "" {
		return site, nil
	}
	data, err := os.ReadFile(path)
	if errors.Is(err, os.ErrNotExist) && !required {
		return site, nil
	}
	if err != nil {
		return site, fmt.Errorf("read site config: %w", err)
	}
	if trimmed := bytes.TrimSpace(data); len(trimmed) == 0 || trimmed[0] != '{' {
		return site, fmt.Errorf("site config must contain one JSON object")
	}
	decoder := json.NewDecoder(bytes.NewReader(data))
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(&site); err != nil {
		return site, fmt.Errorf("parse site config: %w", err)
	}
	if err := decoder.Decode(new(any)); err != io.EOF {
		return site, fmt.Errorf("site config must contain one JSON object")
	}
	if strings.TrimSpace(site.Title) == "" || strings.TrimSpace(site.Language) == "" {
		return site, fmt.Errorf("site title and language cannot be empty")
	}
	if site.BaseURL != "" {
		u, err := url.Parse(site.BaseURL)
		if err != nil || (u.Scheme != "http" && u.Scheme != "https") || u.Host == "" || u.User != nil || u.RawQuery != "" || u.Fragment != "" {
			return site, fmt.Errorf("base_url must be an http(s) URL without credentials, query, or fragment")
		}
		site.BaseURL = strings.TrimRight(site.BaseURL, "/")
	}
	return site, nil
}

func canonicalURL(base, pagePath string) string {
	if base == "" {
		return ""
	}
	u, _ := url.Parse(base)
	u.Path = strings.TrimRight(u.Path, "/") + "/" + pagePath
	u.RawPath = ""
	return u.String()
}
