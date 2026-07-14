# A first build, and a few small lessons.

Every site starts somewhere. This one starts with a folder, a few text files,
and a compiler doing its best.

## The shortest version

```sh
snoopy init my-site
snoopy build -root my-site
```

Snoopy looks through `content/`, renders each Markdown file, and copies the static
assets. Nested folders stay nested. A link to another `.md` page becomes a link
to its `.html` output.

## Keep a good build around

A broken template is an ordinary part of learning. Snoopy finishes rendering in
a temporary directory before replacing the last successful output. Fix the
template and build again.

## A note for future me

The best next feature is probably the one that solves a problem I actually have.
Until then, a small, understandable tool is a perfectly good place to start.

[Back home](../index.md) · [How it works](../about.md)
