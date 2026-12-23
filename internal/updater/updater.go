package updater

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"runtime"
	"strconv"
	"strings"
	"time"
)

// CurrentVersion can be injected at release build time via:
//   -ldflags "-X oopsdo/internal/updater.CurrentVersion=0.3.0"
var CurrentVersion = "0.2.0"

// ReleaseRepo is the GitHub "owner/repo" polled for latest releases.
var ReleaseRepo = "pythonzm/OopsDo"

type UpdateInfo struct {
	CurrentVersion string `json:"currentVersion"`
	LatestVersion  string `json:"latestVersion"`
	HasUpdate      bool   `json:"hasUpdate"`
	ReleaseURL     string `json:"releaseUrl,omitempty"`
	DownloadURL    string `json:"downloadUrl,omitempty"`
	ReleaseNotes   string `json:"releaseNotes,omitempty"`
	PublishedAt    string `json:"publishedAt,omitempty"`
}

type Checker struct {
	httpClient *http.Client
	apiBaseURL string
	repo       string
}

func NewChecker(httpClient *http.Client) *Checker {
	if httpClient == nil {
		httpClient = &http.Client{Timeout: 10 * time.Second}
	}
	return &Checker{
		httpClient: httpClient,
		apiBaseURL: "https://api.github.com",
		repo:       ReleaseRepo,
	}
}

func (c *Checker) Check(ctx context.Context, currentVer string) (UpdateInfo, error) {
	if strings.TrimSpace(currentVer) == "" {
		currentVer = CurrentVersion
	}
	info := UpdateInfo{CurrentVersion: normalizeVer(currentVer)}
	if strings.TrimSpace(c.repo) == "" {
		return info, nil
	}

	endpoint := fmt.Sprintf("%s/repos/%s/releases/latest", strings.TrimRight(c.apiBaseURL, "/"), c.repo)
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, endpoint, nil)
	if err != nil {
		return info, err
	}
	req.Header.Set("Accept", "application/vnd.github+json")
	req.Header.Set("User-Agent", "OopsDo/"+info.CurrentVersion)

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return info, fmt.Errorf("update check failed: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode == http.StatusNotFound {
		// No releases published yet.
		info.LatestVersion = info.CurrentVersion
		return info, nil
	}
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return info, fmt.Errorf("update check HTTP %d", resp.StatusCode)
	}

	body, err := io.ReadAll(io.LimitReader(resp.Body, 1<<20))
	if err != nil {
		return info, err
	}

	type releaseAsset struct {
		Name               string `json:"name"`
		BrowserDownloadURL string `json:"browser_download_url"`
	}
	var rel struct {
		TagName     string         `json:"tag_name"`
		HTMLURL     string         `json:"html_url"`
		Body        string         `json:"body"`
		PublishedAt string         `json:"published_at"`
		Draft       bool           `json:"draft"`
		Prerelease  bool           `json:"prerelease"`
		Assets      []releaseAsset `json:"assets"`
	}
	if err := json.Unmarshal(body, &rel); err != nil {
		return info, fmt.Errorf("decode release json: %w", err)
	}

	latest := normalizeVer(rel.TagName)
	info.LatestVersion = latest
	info.ReleaseURL = rel.HTMLURL
	info.ReleaseNotes = strings.TrimSpace(rel.Body)
	info.PublishedAt = rel.PublishedAt

	pairs := make([]assetEntry, len(rel.Assets))
	for i, a := range rel.Assets {
		pairs[i] = assetEntry{Name: a.Name, URL: a.BrowserDownloadURL}
	}
	info.DownloadURL = selectAssetURL(pairs, runtime.GOOS, runtime.GOARCH)
	if info.DownloadURL == "" {
		info.DownloadURL = rel.HTMLURL
	}

	if !rel.Draft && !rel.Prerelease && CompareSemver(latest, info.CurrentVersion) > 0 {
		info.HasUpdate = true
	}
	return info, nil
}

type assetEntry struct {
	Name string
	URL  string
}

func selectAssetURL(assets []assetEntry, goos, goarch string) string {
	bestScore := 0
	bestURL := ""
	for _, a := range assets {
		score := scoreAsset(strings.ToLower(a.Name), goos, goarch)
		if score > bestScore {
			bestScore = score
			bestURL = a.URL
		}
	}
	return bestURL
}

func scoreAsset(name, goos, goarch string) int {
	switch goos {
	case "darwin":
		if strings.HasSuffix(name, ".dmg") {
			if strings.Contains(name, "universal") || strings.Contains(name, goarch) {
				return 100
			}
			return 80
		}
		if strings.HasSuffix(name, ".zip") && (strings.Contains(name, "darwin") || strings.Contains(name, "mac")) {
			return 60
		}
		return 0
	case "windows":
		isArm := strings.Contains(name, "arm64")
		wantArm := goarch == "arm64"
		if strings.HasSuffix(name, ".msix") {
			if wantArm == isArm {
				return 100
			}
			return 20
		}
		if strings.HasSuffix(name, ".exe") {
			if wantArm == isArm {
				return 80
			}
			return 10
		}
		return 0
	default:
		return 0
	}
}

func normalizeVer(v string) string {
	v = strings.TrimSpace(v)
	v = strings.TrimPrefix(v, "v")
	v = strings.TrimPrefix(v, "V")
	if idx := strings.IndexAny(v, "-+"); idx >= 0 {
		v = v[:idx]
	}
	return v
}

// CompareSemver compares dotted numeric versions (e.g. "0.3.1" vs "0.2.0").
// Returns 1 if a > b, -1 if a < b, 0 if equal.
func CompareSemver(a, b string) int {
	pa := parseParts(normalizeVer(a))
	pb := parseParts(normalizeVer(b))
	maxLen := len(pa)
	if len(pb) > maxLen {
		maxLen = len(pb)
	}
	for i := 0; i < maxLen; i++ {
		va, vb := 0, 0
		if i < len(pa) {
			va = pa[i]
		}
		if i < len(pb) {
			vb = pb[i]
		}
		if va > vb {
			return 1
		}
		if va < vb {
			return -1
		}
	}
	return 0
}

func parseParts(v string) []int {
	if v == "" {
		return nil
	}
	raw := strings.Split(v, ".")
	out := make([]int, len(raw))
	for i, s := range raw {
		n, _ := strconv.Atoi(strings.TrimSpace(s))
		out[i] = n
	}
	return out
}
