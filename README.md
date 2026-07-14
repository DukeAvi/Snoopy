# Snoopy

A small static site generator in Go. Markdown goes in, HTML comes out. No build
pipeline circus required.

## What works today

- Markdown rendering, including tables, fenced code, and heading IDs.
- An HTML template powered by Go's `html/template`.
- Static output you can host anywhere that serves files.
- Nested Markdown pages, navigation data, and local `.md` links rewritten to `.html`.
- Site metadata and optional canonical URLs from a small JSON file.
- Static assets and fresh output on every successful rebuild.
- An embedded starter site that also works from an installed binary.
- A local preview server on `127.0.0.1:8080`.

Paths are configurable, and failed builds report an error without a stack trace.

## Requirements

- Go 1.26.1 or newer.

## Quick start

```sh
git clone https://github.com/DukeAvi/snoopy.git
cd snoopy
go run . init my-site
go run . build -root my-site
go run . serve -root my-site
```

Visit `http://127.0.0.1:8080`. Go downloads the Markdown dependency
on the first run. The local `my-site/` sandbox stays out of Git.

To install the command from this checkout:

```sh
go install .
snoopy init my-site
snoopy build -root my-site
```

Make sure Go's binary directory (`go env GOPATH`, plus `/bin`) is on your `PATH`.
`init` accepts a new or empty directory and refuses to overwrite an existing site.
Its content, config, template, and assets are embedded in the binary.

## Usage

`go run .` and `go run . build` both build the site. To use another directory:

```sh
go run . build -root ../my-site
go run . build -content notes -template templates/default.html -output public
go run . serve -root my-site -addr 127.0.0.1:9090
go run . help
go run . build -help
```

Paths are relative to `-root` (the current directory by default); absolute paths
also work. Keep output separate from your content and templates.

`serve` builds once and starts a local preview. After editing, run `build` in
another terminal and refresh your browser. File watching and live reload are
still future projects. Stop the server with Ctrl+C.

## Project layout

```text
main.go, cli.go         Entry point and commands
build.go, content.go    Page discovery and rendering
output.go              Assets and output replacement
scaffold.go, serve.go   Starter and local preview
snoopy.json             Site settings
templates/default.html  Page wrapper
starter/content/        Starter Markdown, embedded for init
content/index.md        Your local Markdown (ignored)
output/index.html       Generated page (ignored)
assets/                 CSS, images, and other static files
```

## Site settings

Edit `snoopy.json` (or choose a file with `-config`):

```json
{
  "title": "My notebook",
  "description": "Things I make and things I learn.",
  "author": "Your name",
  "language": "en",
  "base_url": "https://example.com/blog"
}
```

The default config file is optional. An explicitly supplied `-config` must exist.
Unknown fields are errors, so a typo does not silently become a new setting.
Leave `base_url` empty for local use; set it to your published site URL (including
any subdirectory) to add canonical links.

## Content and templates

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
| `.Site` | Site settings, e.g. `.Site.Title` and `.Site.Author` |
| `.CanonicalURL` | Published page URL, empty without `base_url` |

Use `{{$.Root}}{{.URL}}` inside a loop over `.Pages` for nested-page navigation.
Content is trusted author input: embedded HTML is preserved, so only build
Markdown you control.

## Assets and output

Files in `assets/` are copied to `output/assets/`; nested directories are kept.
Use `{{.Root}}assets/site.css` in templates to reach an asset from any page.
Choose another source folder with `-assets`. Hidden files are skipped and
symlinks are rejected.

Successful builds replace the output directory, so deleted pages disappear too.
A failed render or asset copy keeps the last good build. Snoopy only replaces
an empty directory or one carrying its `.snoopy-output` marker. If an older
version generated an unmarked directory, choose a fresh `-output` path first.
Keep source files out of output: it belongs to the generator.

## Development

```sh
go fmt ./...
go vet ./...
go test ./...
go test -race ./...
go build -o bin/snoopy .
```

GitHub Actions checks formatting, vet, tests, and compilation on Linux and Windows.
Tests use temporary directories and cover nested links, metadata, starter builds,
asset collisions, output protection, and preview routes.

## Publishing

Run a build, then upload the **contents** of your site's output directory to a
static host. Set `base_url` to the published URL if you want canonical links.
No Go process is needed on the host. The `.snoopy-output` marker is only for
local rebuilds and does not need to be deployed.

## Next up

- A default layout with a little more personality.
- Watch mode, feeds, and whichever small problem needs solving next.

There are no plugins, front matter, or automatic deploys yet. Snoopy keeps the
starting point small enough to understand and change.

## Contributing

Small, focused changes are welcome. Open an issue for a larger idea so we can
talk through how it fits before adding another moving part.
