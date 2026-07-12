# Snoopy

A small static site generator in Go. Markdown goes in, HTML comes out. No build
pipeline circus required.

## What works today

- Markdown rendering, including tables, fenced code, and heading IDs.
- An HTML template powered by Go's `html/template`.
- Static output you can host anywhere that serves files.
- Nested Markdown pages, navigation data, and local `.md` links rewritten to `.html`.

Paths are configurable, and failed builds report an error without a stack trace.

## Requirements

- Go 1.26.1 or newer.

## Quick start

```sh
git clone https://github.com/DukeAvi/snoopy.git
cd snoopy
mkdir -p content
printf '# Hello, internet\n\nA tiny site with big plans.\n' > content/index.md
go run .
```

Open `output/index.html` in a browser. Go downloads the Markdown dependency on
the first run. Your local `content/` and generated `output/` stay out of Git.

## Usage

`go run .` and `go run . build` both build the site. To use another directory:

```sh
go run . build -root ../my-site
go run . build -content notes -template templates/default.html -output public
go run . help
go run . build -help
```

Paths are relative to `-root` (the current directory by default); absolute paths
also work. Keep output separate from your content and templates.

## Project layout

```text
main.go                 Markdown-to-HTML build
templates/default.html  Page wrapper
content/index.md        Your local Markdown (ignored)
output/index.html       Generated page (ignored)
```

## Templates

Every `.md` file under `content/` becomes an `.html` file at the same relative
path: `content/notes/hello.md` becomes `output/notes/hello.html`. Hidden files and
directories are skipped. Non-Markdown files are ignored; symlinks are rejected.

Edit `templates/default.html` to change the page wrapper:

| Field | Meaning |
| --- | --- |
| `.Title` | First H1, falling back to the filename |
| `.Content` | Rendered Markdown |
| `.URL` | Page path from the site root, e.g. `notes/hello.html` |
| `.Root` | Relative prefix back to the root, e.g. `../` |
| `.Pages` | All pages in path order, each with `.Title` and `.URL` |

Use `{{$.Root}}{{.URL}}` inside a loop over `.Pages` for nested-page navigation.
Content is trusted author input: embedded HTML is preserved, so only build
Markdown you control.

## Development

```sh
go fmt ./...
go vet ./...
go test ./...
```

## Next up

- Reusable site settings.
- Static assets, a starter project, and a local preview server.
- A default layout with a little more personality.

## Contributing

Small, focused changes are welcome. Open an issue for a larger idea so we can
talk through how it fits before adding another moving part.
