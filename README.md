# twig-go

Go bindings for [twig-rs](https://github.com/renickbuettner/twig-rs), a Rust implementation of the
[Twig](https://twig.symfony.com) template language. The Rust engine is linked statically via cgo:
no PHP, no shared library at run time.

```go
e, err := twig.New(twig.Options{Templates: map[string]string{
    "hello.twig": "Hello {{ name|title }}!",
}})
if err != nil { log.Fatal(err) }
defer e.Close()

out, err := e.Render("hello.twig", map[string]any{"name": "twig"})
// "Hello Twig!"
```

Options: `TemplatesDir` (filesystem loader) or `Templates` + `SetTemplate` (in memory), `Autoescape`,
`Debug`, `StrictVariables`, `AutoReload`, `RelativeTemplateNames`. Failures are `*twig.Error` with
`Kind` (`syntax`, `runtime`, `loader`, `security`, ...), `TemplateName`, `Line`, `Column`.
An `Engine` is safe for concurrent use.

## Custom filters, functions and tests

```go
e.AddFilter("shout", twig.Spec{Params: []twig.Param{{Name: "v"}}},
    func(a []any) (any, error) { return strings.ToUpper(a[0].(string)) + "!", nil })
e.AddFilter("bold", twig.Spec{Params: []twig.Param{{Name: "v"}}, Safe: []string{"html"}}, boldFn)
e.AddFunction("add", twig.Spec{Params: []twig.Param{{Name: "xs"}}, Variadic: true}, addFn)
e.AddTest("odd", twig.Spec{Params: []twig.Param{{Name: "v"}}}, oddFn)
```

`Spec` declares parameters (`Optional` + `Default`), `Variadic`, `NeedsContext` (context map as first
argument) and `Safe` strategies (the result is not escaped again). Arguments and results cross the
boundary as JSON (numbers arrive as `float64`). Errors and panics in a callback become a Twig
runtime error. Register before rendering; registration takes the engine's write lock. Don't render
with the same engine from inside a callback.

## Layout

| Path | What |
| --- | --- |
| `third_party/twig-rs` | git submodule: the engine (pinned commit) |
| `ffi/` | `twig-ffi` crate: C ABI (`staticlib`), JSON in / string out, panics caught |
| `include/twig.h` | the C header (hand-maintained) |
| `*.go` | the Go package; `link_<os>_<arch>.go` pick `lib/<os>_<arch>/libtwig_ffi.a` |
| `cmd/twig-fetch`, `internal/fetch` | downloads and verifies the release asset (`go generate`) |
| `scripts/build-lib.sh` | builds the static lib for the host or a cross target (any host, `rustup target add` only) |

## Install

The static library (~33 MB per platform) is not in git; it is published as release assets
(`libtwig_ffi_<os>_<arch>.a` + `checksums.txt`, built by `.github/workflows/release.yml` on a `v*` tag).

```sh
# in a project that depends on twig-go (a module in the module cache is read-only,
# so the library goes to the user cache dir and you build with the printed flags):
go get github.com/renickbuettner/twig-go@v0.1.0
eval "$(go run github.com/renickbuettner/twig-go/cmd/twig-fetch@v0.1.0)"   # exports CGO_LDFLAGS
go build ./...

# in a checkout of this repo:
go generate ./...        # -> lib/<os>_<arch>/libtwig_ffi.a
go test ./...
```

`twig-fetch` verifies the SHA-256 from `checksums.txt` before installing. While the repository is
private (or when you hit GitHub's anonymous API rate limit), export `GITHUB_TOKEN` (or `GH_TOKEN`) with read access; also set `GOPRIVATE=github.com/renickbuettner/*`
for `go get`. Flags: `-version`, `-os`, `-arch`, `-out`.

Supported: linux/amd64, linux/arm64, darwin/arm64, darwin/amd64 (other targets fail with a
compile error). Versions of the Go module and of the release assets must match.

### Troubleshooting

| Symptom | Cause / fix |
| --- | --- |
| `cannot find -ltwig_ffi` | The static library is missing. Run the `twig-fetch` line above for the same version as your `go.mod` and keep `CGO_LDFLAGS` set for the build (also in CI and Docker). |
| `twig-fetch: ... 404 Not Found` | The release tag does not exist (use the tag shown by `go list -m github.com/renickbuettner/twig-go`). |
| `cgo: C compiler "gcc" not found` / `CGO_ENABLED=0` | The package needs cgo and a C toolchain; it cannot be built with `CGO_ENABLED=0`. |
| `#error twig-go ships a static library only ...` | Unsupported platform (only linux/darwin on amd64/arm64). |
| Version mismatch (`twig.FFIVersion()` differs from the module version) | Re-run `twig-fetch` with the module's version; the cache is per version. |

## Build from source

```sh
git clone --recurse-submodules https://github.com/renickbuettner/twig-go   # or: git submodule update --init
scripts/build-lib.sh                    # -> lib/<os>_<arch>/libtwig_ffi.a  (needs Rust)
scripts/build-lib.sh aarch64-apple-darwin   # cross target from any host (rustup target add is enough)
```

## Status

Pre-release (`0.x`, API may change). Context values cross the
boundary as JSON (ints stay ints; Go structs go through `encoding/json`).

To bump the engine: `git -C third_party/twig-rs pull origin main && git add third_party/twig-rs`.

## Security

Templates are trusted input; see [SECURITY.md](SECURITY.md). Third-party notices:
[THIRD_PARTY_NOTICES.md](THIRD_PARTY_NOTICES.md). MIT licensed.
