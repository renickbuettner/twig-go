package fetch

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func fakeGitHub(t *testing.T, lib []byte, sum string) *httptest.Server {
	t.Helper()
	mux := http.NewServeMux()
	rel := `{"tag_name":"v1.2.3","assets":[{"id":1,"name":"libtwig_ffi_linux_amd64.a"},{"id":2,"name":"checksums.txt"}]}`
	mux.HandleFunc("/repos/o/r/releases/tags/v1.2.3", func(w http.ResponseWriter, r *http.Request) { fmt.Fprint(w, rel) })
	mux.HandleFunc("/repos/o/r/releases/latest", func(w http.ResponseWriter, r *http.Request) { fmt.Fprint(w, rel) })
	mux.HandleFunc("/repos/o/r/releases/assets/1", func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("Authorization") != "Bearer tok" || r.Header.Get("Accept") != "application/octet-stream" {
			http.Error(w, "nope", http.StatusUnauthorized)
			return
		}
		w.Write(lib)
	})
	mux.HandleFunc("/repos/o/r/releases/assets/2", func(w http.ResponseWriter, r *http.Request) {
		fmt.Fprintf(w, "deadbeef  other.a\n%s  libtwig_ffi_linux_amd64.a\n", sum)
	})
	return httptest.NewServer(mux)
}

func TestFetch(t *testing.T) {
	lib := []byte("!<arch>\nfake")
	s := sha256.Sum256(lib)
	srv := fakeGitHub(t, lib, hex.EncodeToString(s[:]))
	defer srv.Close()
	c := &Client{API: srv.URL, Repo: "o/r", Token: "tok"}

	for _, v := range []string{"v1.2.3", "latest"} {
		dir := filepath.Join(t.TempDir(), "lib", "linux_amd64")
		tag, err := c.Fetch(context.Background(), v, "linux", "amd64", dir)
		if err != nil || tag != "v1.2.3" {
			t.Fatalf("%s: %q, %v", v, tag, err)
		}
		got, _ := os.ReadFile(filepath.Join(dir, "libtwig_ffi.a"))
		if string(got) != string(lib) {
			t.Fatalf("content %q", got)
		}
		if ents, _ := os.ReadDir(dir); len(ents) != 1 {
			t.Fatalf("temp files left behind: %v", ents)
		}
	}
}

func TestFetchRejectsBadChecksumAndPlatform(t *testing.T) {
	srv := fakeGitHub(t, []byte("tampered"), strings.Repeat("0", 64))
	defer srv.Close()
	c := &Client{API: srv.URL, Repo: "o/r", Token: "tok"}
	dir := t.TempDir()
	if _, err := c.Fetch(context.Background(), "v1.2.3", "linux", "amd64", dir); err == nil || !strings.Contains(err.Error(), "checksum mismatch") {
		t.Fatalf("want checksum mismatch, got %v", err)
	}
	if _, err := os.Stat(filepath.Join(dir, "libtwig_ffi.a")); err == nil {
		t.Fatal("library must not be installed after a checksum failure")
	}
	if _, err := c.Fetch(context.Background(), "v1.2.3", "windows", "amd64", dir); err == nil || !strings.Contains(err.Error(), "no asset") {
		t.Fatalf("want missing asset, got %v", err)
	}
	if _, err := (&Client{API: srv.URL, Repo: "o/r"}).Fetch(context.Background(), "v1.2.3", "linux", "amd64", dir); err == nil {
		t.Fatal("missing token must fail against the fake private API")
	}
}
