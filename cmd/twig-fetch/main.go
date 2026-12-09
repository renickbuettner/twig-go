// Command twig-fetch downloads the prebuilt static library (libtwig_ffi.a) that the twig package
// links against.
//
// In a checkout of twig-go:           go generate ./...
// For a project that depends on it:   go run github.com/renickbuettner/twig-go/cmd/twig-fetch@<version>
//
// A module in the Go module cache is read-only, so outside a checkout the library goes to the
// user cache directory and the command prints the CGO_LDFLAGS to build with.
package main

import (
	"context"
	"flag"
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"runtime/debug"
	"strings"
	"time"

	"github.com/renickbuettner/twig-go/internal/fetch"
)

func main() {
	var (
		version = flag.String("version", "", `release tag (default: the version of this tool, else "latest")`)
		goos    = flag.String("os", runtime.GOOS, "target GOOS")
		goarch  = flag.String("arch", runtime.GOARCH, "target GOARCH")
		out     = flag.String("out", "", "directory for libtwig_ffi.a (default: ./lib/<os>_<arch> in a checkout, else the user cache)")
	)
	flag.Parse()

	ver := *version
	if ver == "" {
		ver = "latest"
		if bi, ok := debug.ReadBuildInfo(); ok && bi.Main.Version != "" && bi.Main.Version != "(devel)" {
			ver = bi.Main.Version
		}
	}
	plat := *goos + "_" + *goarch
	dir, inCheckout := *out, false
	if dir == "" {
		if _, err := os.Stat("go.mod"); err == nil && fileHas("go.mod", "module github.com/renickbuettner/twig-go") {
			dir, inCheckout = filepath.Join("lib", plat), true
		} else {
			cache, err := os.UserCacheDir()
			if err != nil {
				fatal(err)
			}
			dir = filepath.Join(cache, "twig-go", ver, plat)
		}
	}

	token := os.Getenv("GITHUB_TOKEN")
	if token == "" {
		token = os.Getenv("GH_TOKEN")
	}
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Minute)
	defer cancel()
	tag, err := (&fetch.Client{Token: token}).Fetch(ctx, ver, *goos, *goarch, dir)
	if err != nil {
		fatal(err)
	}
	fmt.Fprintf(os.Stderr, "twig-fetch: %s -> %s\n", tag, filepath.Join(dir, "libtwig_ffi.a"))
	if !inCheckout {
		abs, _ := filepath.Abs(dir)
		fmt.Printf("export CGO_LDFLAGS=\"-L%s\"\n", abs)
	}
}

func fileHas(path, s string) bool {
	b, err := os.ReadFile(path)
	return err == nil && strings.HasPrefix(string(b), s)
}

func fatal(err error) {
	fmt.Fprintln(os.Stderr, "twig-fetch:", err)
	os.Exit(1)
}
