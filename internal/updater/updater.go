package updater

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strconv"
	"strings"
	"time"
)

// CurrentVersion can be injected at release build time via:
//   -ldflags "-X pintodo/internal/updater.CurrentVersion=0.3.0"
var CurrentVersion = "0.2.0"

// ReleaseRepo is the GitHub "owner/repo" polled for latest releases.
var ReleaseRepo = "pythonzm/todo"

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
	req.Header.Set("User-Agent", "PinTodo/"+info.CurrentVersion)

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

	var rel struct {
		TagName     string `json:"tag_name"`
		HTMLURL     string `json:"html_url"`
		Body        string `json:"body"`
		PublishedAt string `json:"published_at"`
		Draft       bool   `json:"draft"`
		Prerelease  bool   `json:"prerelease"`
		Assets      []struct {
			Name               string `json:"name"`
			BrowserDownloadURL string `json:"browser_download_url"`
		} `json:"assets"`
	}
	if err := json.Unmarshal(body, &rel); err != nil {
		return info, fmt.Errorf("decode release json: %w", err)
	}

	latest := normalizeVer(rel.TagName)
	info.LatestVersion = latest
	info.ReleaseURL = rel.HTMLURL
	info.ReleaseNotes = strings.TrimSpace(rel.Body)
	info.PublishedAt = rel.PublishedAt

	for _, a := range rel.Assets {
		lower := strings.ToLower(a.Name)
		if strings.HasSuffix(lower, ".msix") || strings.HasSuffix(lower, ".exe") {
			info.DownloadURL = a.BrowserDownloadURL
			if strings.HasSuffix(lower, ".msix") {
				break
			}
		}
	}
	if info.DownloadURL == "" {
		info.DownloadURL = rel.HTMLURL
	}

	if !rel.Draft && !rel.Prerelease && CompareSemver(latest, info.CurrentVersion) > 0 {
		info.HasUpdate = true
	}
	return info, nil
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
