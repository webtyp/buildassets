# buildassets
<img src="docs/img/badges.svg">

## Why This Exists

webtyp has three kinds of code: what reaches the browser (`frontend/`), what runs on the server and the edge (`backend/`), and what only runs while `sitec` builds the site — the stylesheets of `css.go`, the geometry of `svg.go`, the variants of `image.go`. The third kind must never ship: it would load the page with code nobody runs.

- **Without it:** a build-time library stayed out of the page only through `//go:build !wasm` on every file, and a missing tag shipped it silently.
- **With it:** the library imports `webtyp.com/buildassets` once; `sitec` refuses any shipped module that reaches it and names the import chain.

The idea is vanilla-extract's [`.css.ts`](https://vanilla-extract.style/) (runs at build, nothing of it ships); Go compiles packages, not files, so the mark is a package path.

## Before You Start

- One package's build-time files go in its `buildassets/` folder (`rangeslider/buildassets/css.go`), not here: that folder already carries the mark in its path.
- This marker is for a library that is build-time **as a whole**: `webtyp.com/css`, `webtyp.com/widgetstyle`.

## Step-by-Step Guide

1. Add one blank import in any file of the library:

```go
// Package widgetstyle is the stylesheet DSL; it only runs while sitec builds.
package widgetstyle

import _ "webtyp.com/buildassets"
```

2. Remove every `//go:build !wasm` of the library: the marker replaces them.
3. Import the library only from `buildassets/` folders or from another marked library; `gotest` reports any other importer of a `buildassets/` folder, and `sitec` refuses a page or edge build that reaches the marker.

## Documentation Map

| File | What it holds |
|---|---|
| [buildassets.go](buildassets.go) | the marker package and its contract |
