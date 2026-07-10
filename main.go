package main

import (
	"html/template"
	"os"

	"github.com/gomarkdown/markdown"
	"github.com/gomarkdown/markdown/parser"
)

func main() {
	// Read Markdown source
	content, err := os.ReadFile("content/index.md")
	if err != nil {
		panic(err)
	}

	// Configure the Markdown parser
	extensions := parser.CommonExtensions | parser.AutoHeadingIDs
	mdParser := parser.NewWithExtensions(extensions)

	// md -> html
	html := markdown.ToHTML(content, mdParser, nil)

	tmpl, err := template.ParseFiles("templates/default.html")
	if err != nil {
		panic(err)
	}

	// Make sure the output directory exists.
	err = os.MkdirAll("output", 0755)
	if err != nil {
		panic(err)
	}

	// HTML output
	out, err := os.Create("output/index.html")
	if err != nil {
		panic(err)
	}
	defer out.Close()

	// HTML -> template (HTML)
	err = tmpl.Execute(out, struct {
		Content template.HTML
	}{
		Content: template.HTML(html),
	})
	if err != nil {
		panic(err)
	}
}
