# Changelog

## 0.1.3 - 2026-12-10

- `go.mod`: retract v0.1.1 (its release was withdrawn; use v0.1.2 or later).

## 0.1.2 - 2026-12-10

- Release libraries for all platforms are cross-built on ubuntu (no macOS/ARM runners needed).

## 0.1.1 - 2026-12-10

- Docs: setup and troubleshooting notes for the missing static library (package documentation and README).

## 0.1.0 - 2026-12-09

First release.

- Go package `twig`: `New`, `Render`, `SetTemplate`, `Close`; filesystem or in-memory templates;
  autoescape, debug, strict variables, auto reload and relative template names.
- `*twig.Error` with kind, template name, line and column.
- Custom filters, functions and tests implemented in Go (`AddFilter`, `AddFunction`, `AddTest`).
- Static Rust library (`libtwig_ffi.a`) for linux/darwin on amd64/arm64, published as release assets;
  `cmd/twig-fetch` / `go generate` downloads and verifies it.
- Engine: twig-rs at `e043387` (Twig 3.31.1 semantics).
