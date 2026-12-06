<div align="center">

<img src="assets/terminal.png" alt="Snoopy logo: a smiling pixel-art terminal" width="140">

# Snoopy

**A small static site generator written in Go.**
Markdown in, HTML out, nothing else to run.

[![Go CI](https://github.com/DukeAvi/snoopy/actions/workflows/go.yml/badge.svg)](https://github.com/DukeAvi/snoopy/actions/workflows/go.yml)
![Go version](https://img.shields.io/badge/go-1.26.1%2B-00ADD8?logo=go&logoColor=white)
![Status](https://img.shields.io/badge/status-in%20development-orange)

[**Live site: snoopy.avrit.dev**](https://snoopy.avrit.dev) · [Quick start](#quick-start) · [Usage](#usage) · [Configuration](#site-settings) · [Roadmap](#roadmap)

</div>

---

Snoopy is a static site generator I'm building while learning Go. It turns a
folder of Markdown files into a plain HTML site you can host anywhere, and I
want to use it for my own site as it develops. Its own site, built with Snoopy
itself, lives at **[snoopy.avrit.dev](https://snoopy.avrit.dev)**.

## Features

- **Markdown rendering** with tables, fenced code, and heading IDs.
- **Go `html/template` pages** so you control the wrapper completely.
- **Nested pages and navigation.** Local `.md` links are rewritten to `.html`.
- **Site metadata** and optional canonical URLs from one small JSON file.
- **Static assets** copied across, with a fresh output on every successful rebuild.
- **Embedded starter site** that works from an installed binary, no checkout needed.
- **Local preview server** on `127.0.0.1:8080`.
- **Responsive default theme** with page navigation and readable typography.
  It uses local assets and system fonts, with no JavaScript and no external requests.

Paths are configurable, and failed builds report a clear error instead of a stack trace.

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

Then visit <http://127.0.0.1:8080>. Go downloads the Markdown dependency on the
first run, and the local `my-site/` directory is ignored by Git.

### Install the command

```sh
go install .
snoopy init my-site
snoopy build -root my-site
```

Make sure Go's binary directory (`go env GOPATH`, plus `/bin`) is on your `PATH`.

> [!NOTE]
> `init` accepts a new or empty directory and refuses to overwrite an existing
> site. Its content, config, template, and assets are embedded in the binary.

## Usage

`go run .` and `go run . build` both build the site. To use another directory
or custom paths:

```sh
go run . build -root ../my-site
go run . build -content notes -template templates/default.html -output public
go run . serve -root my-site -addr 127.0.0.1:9090
go run . help
go run . build -help
```

| Command | What it does |
| --- | --- |
| `snoopy init <dir>` | Create a starter site in a new or empty directory |
| `snoopy build` | Render Markdown to HTML (the default command) |
| `snoopy serve` | Build once, then start a local preview |
| `snoopy help` | Show usage |

| Flag | Meaning |
| --- | --- |
| `-root` | Site directory (default: current directory) |
| `-content` | Markdown directory, relative to root |
| `-template` | HTML template, relative to root |
| `-output` | Output directory, relative to root |
| `-config` | Site JSON, relative to root (optional by default) |
| `-assets` | Static files, copied to `output/assets` |
| `-addr` | Preview listen address (`serve` only) |

Paths are relative to `-root`; absolute paths also work. Keep output separate
from your content and templates.

> [!TIP]
> `serve` builds once and starts a preview. After editing, run `build` in another
> terminal and refresh your browser. File watching and live reload are not
> implemented yet. Stop the server with Ctrl+C.

## Project layout

```text
main.go, cli.go          Entry point and commands
build.go, content.go     Page discovery and rendering
output.go                Assets and output replacement
scaffold.go, serve.go    Starter and local preview
snoopy.json              Site settings
templates/default.html   Page wrapper
starter/content/         Starter Markdown, embedded for init
content/index.md         Your local Markdown (ignored)
output/index.html        Generated page (ignored)
assets/                  CSS, images, and other static files
```

## Site settings

Edit `snoopy.json`, or choose a file with `-config`:

```json
{
  "title": "My notebook",
  "description": "Notes on my projects and learning Go.",
  "author": "Your name",
  "language": "en",
  "base_url": "https://example.com/blog"
}
```

- The default config file is optional. An explicitly supplied `-config` must exist.
- Unknown fields are errors, so a typo never silently becomes a new setting.
- Leave `base_url` empty for local use. Set it to your published site URL
  (including any subdirectory) to add canonical links.

## Content and templates

Every `.md` file under `content/` becomes an `.html` file at the same relative
path: `content/notes/hello.md` becomes `output/notes/hello.html`. Hidden files
and directories are skipped, non-Markdown files are ignored, and symlinks are
rejected.

Edit `templates/default.html` to change the page wrapper. These fields are available:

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

> [!WARNING]
> Content is trusted author input. Embedded HTML is preserved, so only build
> Markdown you control.

### Theming

The default theme includes active-page navigation, a skip link, visible keyboard
focus, and a compact page menu on smaller screens. Change the colors at the top
of `assets/site.css`, or replace the template entirely.

## Assets and output

- Files in `assets/` are copied to `output/assets/`, and nested directories are kept.
- Use `{{.Root}}assets/site.css` in templates to reach an asset from any page.
- Choose another source folder with `-assets`. Hidden files are skipped and
  symlinks are rejected.

Successful builds replace the output directory, so deleted pages disappear too.
A failed render or asset copy keeps the last good build. Snoopy only replaces an
empty directory or one carrying its `.snoopy-output` marker. If an older version
generated an unmarked directory, choose a fresh `-output` path first. Keep source
files out of output: it belongs to the generator.

## Publishing

1. Run a build.
2. Upload the **contents** of your site's output directory to any static host.
3. Set `base_url` to the published URL if you want canonical links.

No Go process is needed on the host. The `.snoopy-output` marker is only for
local rebuilds and does not need to be deployed.

## Development

```sh
go fmt ./...
go vet ./...
go test ./...
go test -race ./...
go build -o bin/snoopy .
```

GitHub Actions checks formatting, vet, tests, and compilation on Linux and
Windows. Tests use temporary directories and cover nested links, metadata,
starter builds, asset collisions, output protection, and preview routes.

## Roadmap

- [ ] File watching and live reload
- [ ] RSS feeds

Plugins, front matter, and automatic deployment are not implemented yet.

## Credits

Go gopher artwork by [Renee French](https://reneefrench.blogspot.com/),
licensed under [CC BY 4.0](https://creativecommons.org/licenses/by/4.0/).
See [`assets/gopher-LICENSE.txt`](assets/gopher-LICENSE.txt).

---

<div align="center">

Made by [DukeAvi](https://github.com/DukeAvi) · [snoopy.avrit.dev](https://snoopy.avrit.dev)

</div>
