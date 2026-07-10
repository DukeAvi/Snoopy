package main

import (
	"html/template"
	"os"

	"github.com/gomarkdown/markdown"
	"github.com/gomarkdown/markdown/parser"
)

func main() {
	// from md src
	content, err := os.ReadFile("content/index.md")
	if err != nil {
		panic(err)
	}

	// Configure the Markdown parser
	extensions := parser.CommonExtensions | parser.AutoHeadingIDs
	mdParser := parser.NewWithExtensions(extensions)

	// md -> HTML
	html := markdown.ToHTML(content, mdParser, nil)

	// Load HTML template
	tmpl, err := template.ParseFiles("templates/default.html")
	if err != nil {
		panic(err)
	}

	// HTML output
	out, err := os.Create("output/index.html")
	if err != nil {
		panic(err)
	}
	defer out.Close()

	// html -> template(html)
	err = tmpl.Execute(out, struct {
		Content template.HTML
	}{
		Content: template.HTML(html),
	})
	if err != nil {
		panic(err)
	}
}
