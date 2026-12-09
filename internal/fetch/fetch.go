// Package fetch downloads the prebuilt libtwig_ffi.a of a GitHub release and verifies its checksum.
package fetch

import (
	"bufio"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strings"
)

// Repo is the GitHub repository that publishes the release assets.
const Repo = "renickbuettner/twig-go"

// AssetName is the release asset for a platform, e.g. libtwig_ffi_linux_amd64.a.
func AssetName(goos, goarch string) string {
	return fmt.Sprintf("libtwig_ffi_%s_%s.a", goos, goarch)
}

// ChecksumsName is the release asset that lists "<sha256>  <asset>" lines.
const ChecksumsName = "checksums.txt"

// Client talks to the GitHub REST API. Token is optional for public repositories and required
// for private ones (GITHUB_TOKEN / GH_TOKEN).
type Client struct {
	API   string // default https://api.github.com
	Repo  string // default Repo
	Token string
	HTTP  *http.Client
}

type release struct {
	TagName string `json:"tag_name"`
	Assets  []struct {
		ID   int64  `json:"id"`
		Name string `json:"name"`
	} `json:"assets"`
}

func (c *Client) get(ctx context.Context, url, accept string) (*http.Response, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("Accept", accept)
	req.Header.Set("X-GitHub-Api-Version", "2022-11-28")
	if c.Token != "" {
		req.Header.Set("Authorization", "Bearer "+c.Token)
	}
	h := c.HTTP
	if h == nil {
		h = http.DefaultClient
	}
	resp, err := h.Do(req)
	if err != nil {
		return nil, err
	}
	if resp.StatusCode != http.StatusOK {
		defer resp.Body.Close()
		hint := ""
		if resp.StatusCode == http.StatusNotFound && c.Token == "" {
			hint = " (private repository? set GITHUB_TOKEN)"
		}
		return nil, fmt.Errorf("GET %s: %s%s", url, resp.Status, hint)
	}
	return resp, nil
}

// Fetch downloads the library for goos/goarch of the release `version` ("latest" for the newest)
// into dir/libtwig_ffi.a and returns the resolved tag. The file is only moved into place after
// the checksum matched.
func (c *Client) Fetch(ctx context.Context, version, goos, goarch, dir string) (string, error) {
	api, repo := c.API, c.Repo
	if api == "" {
		api = "https://api.github.com"
	}
	if repo == "" {
		repo = Repo
	}
	url := fmt.Sprintf("%s/repos/%s/releases/tags/%s", api, repo, version)
	if version == "" || version == "latest" {
		url = fmt.Sprintf("%s/repos/%s/releases/latest", api, repo)
	}
	resp, err := c.get(ctx, url, "application/vnd.github+json")
	if err != nil {
		return "", err
	}
	var rel release
	err = json.NewDecoder(resp.Body).Decode(&rel)
	resp.Body.Close()
	if err != nil {
		return "", fmt.Errorf("decode release: %w", err)
	}
	ids := map[string]int64{}
	for _, a := range rel.Assets {
		ids[a.Name] = a.ID
	}
	asset := AssetName(goos, goarch)
	assetID, ok := ids[asset]
	if !ok {
		return "", fmt.Errorf("release %s has no asset %s (unsupported platform?)", rel.TagName, asset)
	}
	sumsID, ok := ids[ChecksumsName]
	if !ok {
		return "", fmt.Errorf("release %s has no %s", rel.TagName, ChecksumsName)
	}
	download := func(id int64) (*http.Response, error) {
		return c.get(ctx, fmt.Sprintf("%s/repos/%s/releases/assets/%d", api, repo, id), "application/octet-stream")
	}

	sumsResp, err := download(sumsID)
	if err != nil {
		return "", err
	}
	want, err := parseChecksum(sumsResp.Body, asset)
	sumsResp.Body.Close()
	if err != nil {
		return "", err
	}

	if err := os.MkdirAll(dir, 0o755); err != nil {
		return "", err
	}
	tmp, err := os.CreateTemp(dir, ".libtwig_ffi-*")
	if err != nil {
		return "", err
	}
	defer os.Remove(tmp.Name())
	libResp, err := download(assetID)
	if err != nil {
		tmp.Close()
		return "", err
	}
	h := sha256.New()
	_, err = io.Copy(io.MultiWriter(tmp, h), libResp.Body)
	libResp.Body.Close()
	if cerr := tmp.Close(); err == nil {
		err = cerr
	}
	if err != nil {
		return "", err
	}
	if got := hex.EncodeToString(h.Sum(nil)); got != want {
		return "", fmt.Errorf("checksum mismatch for %s: got %s, want %s", asset, got, want)
	}
	if err := os.Rename(tmp.Name(), filepath.Join(dir, "libtwig_ffi.a")); err != nil {
		return "", err
	}
	return rel.TagName, nil
}

func parseChecksum(r io.Reader, asset string) (string, error) {
	sc := bufio.NewScanner(r)
	for sc.Scan() {
		f := strings.Fields(sc.Text())
		if len(f) == 2 && strings.TrimPrefix(f[1], "*") == asset {
			return strings.ToLower(f[0]), nil
		}
	}
	if err := sc.Err(); err != nil {
		return "", err
	}
	return "", fmt.Errorf("no checksum for %s in %s", asset, ChecksumsName)
}
