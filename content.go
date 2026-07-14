package main

import (
	"fmt"
	stdhtml "html"
	"html/template"
	"io/fs"
	"net/url"
	"os"
	"path/filepath"
	"strings"

	"github.com/gomarkdown/markdown"
	"github.com/gomarkdown/markdown/ast"
	"github.com/gomarkdown/markdown/html"
	"github.com/gomarkdown/markdown/parser"
)

type page struct {
	Title        string
	URL          string
	Root         string
	Content      template.HTML
	Pages        []pageLink
	Site         siteConfig
	CanonicalURL string
	path         string
}

type pageLink struct {
	Title string
	URL   string
}

func readPages(dir string) ([]page, error) {
	info, err := os.Lstat(dir)
	if err != nil {
		return nil, fmt.Errorf("read content: %w", err)
	}
	if !info.IsDir() {
		return nil, fmt.Errorf("content must be a directory, not a file or symlink")
	}
	var pages []page
	err = filepath.WalkDir(dir, func(path string, entry fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if entry.Type()&os.ModeSymlink != 0 {
			return fmt.Errorf("symlinks are not supported: %s", path)
		}
		if strings.HasPrefix(entry.Name(), ".") && path != dir {
			if entry.IsDir() {
				return filepath.SkipDir
			}
			return nil
		}
		if entry.IsDir() || !strings.EqualFold(filepath.Ext(path), ".md") {
			return nil
		}
		if !entry.Type().IsRegular() {
			return fmt.Errorf("content is not a regular file: %s", path)
		}
		source, err := os.ReadFile(path)
		if err != nil {
			return err
		}
		rel, err := filepath.Rel(dir, path)
		if err != nil {
			return err
		}
		pages = append(pages, markdownPage(rel, source))
		return nil
	})
	if err != nil {
		return nil, fmt.Errorf("read content: %w", err)
	}
	if len(pages) == 0 {
		return nil, fmt.Errorf("no Markdown pages in %s", dir)
	}
	return pages, nil
}

func markdownPage(path string, source []byte) page {
	output := strings.TrimSuffix(filepath.ToSlash(path), filepath.Ext(path)) + ".html"
	p := page{URL: (&url.URL{Path: output}).String(), path: output, Root: strings.Repeat("../", strings.Count(output, "/"))}
	mdParser := parser.NewWithExtensions(parser.CommonExtensions | parser.AutoHeadingIDs)
	doc := markdown.Parse(markdown.NormalizeNewlines(source), mdParser)
	ast.WalkFunc(doc, func(node ast.Node, entering bool) ast.WalkStatus {
		if !entering {
			return ast.GoToNext
		}
		if heading, ok := node.(*ast.Heading); ok && heading.Level == 1 && p.Title == "" {
			p.Title = headingText(heading)
		}
		if link, ok := node.(*ast.Link); ok {
			link.Destination = []byte(htmlLink(string(link.Destination)))
		}
		return ast.GoToNext
	})
	if p.Title == "" {
		p.Title = strings.TrimSuffix(filepath.Base(path), filepath.Ext(path))
		p.Title = strings.NewReplacer("-", " ", "_", " ").Replace(p.Title)
		if p.Title == "index" {
			p.Title = "Home"
		}
	}
	// Only author-controlled Markdown gets to skip template escaping.
	p.Content = template.HTML(markdown.Render(doc, html.NewRenderer(html.RendererOptions{Flags: html.CommonFlags})))
	return p
}

func headingText(heading *ast.Heading) string {
	var text strings.Builder
	ast.WalkFunc(heading, func(node ast.Node, entering bool) ast.WalkStatus {
		if entering {
			switch n := node.(type) {
			case *ast.Text:
				text.Write(n.Literal)
			case *ast.Code:
				text.Write(n.Literal)
			}
		}
		return ast.GoToNext
	})
	return stdhtml.UnescapeString(strings.Join(strings.Fields(text.String()), " "))
}

func htmlLink(destination string) string {
	u, err := url.Parse(destination)
	if err != nil || u.IsAbs() || u.Host != "" || !strings.EqualFold(filepath.Ext(u.Path), ".md") {
		return destination
	}
	u.Path = strings.TrimSuffix(u.Path, filepath.Ext(u.Path)) + ".html"
	u.RawPath = ""
	return u.String()
}
