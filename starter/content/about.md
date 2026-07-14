# A small generator, on purpose.

Snoopy turns Markdown files into a static site. It's a hobby project in Go,
built one small step at a time.

## The moving parts

| You write | Snoopy makes |
| --- | --- |
| `content/index.md` | `output/index.html` |
| `content/notes/hello.md` | `output/notes/hello.html` |
| `assets/site.css` | `output/assets/site.css` |

The page wrapper is a Go HTML template. The content is Markdown. Everything in
`output/` is ready for any host that serves static files.

## Make it yours

Change the title, description, language, and author in `snoopy.json`. Then replace
these starter pages with whatever you're excited to share.

The goal is a useful starting point with room for the interesting bits you want
to add yourself.

[Back to the beginning](index.md)
