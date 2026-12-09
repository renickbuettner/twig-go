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
| `scripts/build-lib.sh` | builds the static lib for the host or a cross target (`cargo-zigbuild`) |

## Build

```sh
git clone --recurse-submodules <repo>   # or: git submodule update --init
scripts/build-lib.sh                    # -> lib/linux_amd64/libtwig_ffi.a
go test ./...
```

Supported: linux/amd64, linux/arm64, darwin/arm64, darwin/amd64. Cross-build with
`scripts/build-lib.sh aarch64-apple-darwin` (needs `cargo-zigbuild`).

## Status

Private, pre-release. The static library is ~33 MB and is **not** committed (`lib/` is ignored), so
`go get` alone does not work yet. Before publishing, decide on distribution: release assets fetched
by a `go generate` step, or committed per-platform libs (e.g. via Git LFS). Context values cross the
boundary as JSON (ints stay ints; Go structs go through `encoding/json`).

To bump the engine: `git -C third_party/twig-rs pull origin main && git add third_party/twig-rs`.
