package syncer

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"sort"
	"strings"
	"time"

	"pintodo/internal/domain"
)

const DefaultRemoteFilename = "pintodo-data.json"

type SyncResult struct {
	SyncedAt        time.Time `json:"syncedAt"`
	RemoteExisted   bool      `json:"remoteExisted"`
	MergedChanged   bool      `json:"mergedChanged"`
	Uploaded        bool      `json:"uploaded"`
	ListsCount      int       `json:"listsCount"`
	TasksCount      int       `json:"tasksCount"`
	ResolvedURL     string    `json:"resolvedUrl"`
}

// MergeWorkspaces performs deterministic last-write-wins (LWW) merging of local and remote
// WorkspaceData using UpdatedAt timestamps plus DeletedLists / DeletedTasks tombstones.
func MergeWorkspaces(local, remote domain.WorkspaceData, now time.Time) domain.WorkspaceData {
	// 1. Union tombstones keeping the newest deletion timestamp per ID.
	delLists := mergeTombstones(local.DeletedLists, remote.DeletedLists)
	delTasks := mergeTombstones(local.DeletedTasks, remote.DeletedTasks)

	// 2. Merge Lists by ID (LWW by UpdatedAt; tombstone wins if newer than list UpdatedAt).
	listByID := make(map[string]domain.TaskList, len(local.Lists)+len(remote.Lists))
	for _, l := range local.Lists {
		listByID[l.ID] = l
	}
	for _, rl := range remote.Lists {
		if existing, ok := listByID[rl.ID]; !ok || rl.UpdatedAt.After(existing.UpdatedAt) {
			listByID[rl.ID] = rl
		}
	}

	mergedLists := make([]domain.TaskList, 0, len(listByID))
	liveLists := make(map[string]bool, len(listByID))
	for id, l := range listByID {
		if delAt, deleted := delLists[id]; deleted && !l.UpdatedAt.After(delAt) {
			continue
		}
		delete(delLists, id)
		mergedLists = append(mergedLists, l)
		liveLists[id] = true
	}

	sort.SliceStable(mergedLists, func(i, j int) bool {
		if mergedLists[i].Order != mergedLists[j].Order {
			return mergedLists[i].Order < mergedLists[j].Order
		}
		return mergedLists[i].CreatedAt.Before(mergedLists[j].CreatedAt)
	})

	// Guarantee at least one list survives (fallback to local active list or default).
	if len(mergedLists) == 0 {
		fallback := domain.NewDefaultWorkspace(now)
		mergedLists = fallback.Lists
		liveLists[mergedLists[0].ID] = true
	}

	// 3. Merge Tasks by ID (LWW by UpdatedAt; tombstone wins if newer than task UpdatedAt).
	taskByID := make(map[string]domain.Task, len(local.Tasks)+len(remote.Tasks))
	for _, t := range local.Tasks {
		taskByID[t.ID] = t
	}
	for _, rt := range remote.Tasks {
		if existing, ok := taskByID[rt.ID]; !ok || rt.UpdatedAt.After(existing.UpdatedAt) {
			taskByID[rt.ID] = rt
		}
	}

	mergedTasks := make([]domain.Task, 0, len(taskByID))
	for id, t := range taskByID {
		if !liveLists[t.ListID] {
			continue
		}
		if delAt, deleted := delTasks[id]; deleted && !t.UpdatedAt.After(delAt) {
			continue
		}
		delete(delTasks, id)
		mergedTasks = append(mergedTasks, t)
	}

	sort.SliceStable(mergedTasks, func(i, j int) bool {
		if mergedTasks[i].ListID != mergedTasks[j].ListID {
			return mergedTasks[i].ListID < mergedTasks[j].ListID
		}
		if mergedTasks[i].Order != mergedTasks[j].Order {
			return mergedTasks[i].Order < mergedTasks[j].Order
		}
		return mergedTasks[i].CreatedAt.Before(mergedTasks[j].CreatedAt)
	})

	activeListID := local.ActiveListID
	if !liveLists[activeListID] {
		if liveLists[remote.ActiveListID] {
			activeListID = remote.ActiveListID
		} else {
			activeListID = mergedLists[0].ID
		}
	}

	out := domain.WorkspaceData{
		SchemaVersion: domain.WorkspaceSchemaVersion,
		ActiveListID:  activeListID,
		Lists:         mergedLists,
		Tasks:         mergedTasks,
		DeletedLists:  nonEmptyTombstones(delLists),
		DeletedTasks:  nonEmptyTombstones(delTasks),
	}
	return domain.NormalizeWorkspace(out, now)
}

func mergeTombstones(a, b map[string]time.Time) map[string]time.Time {
	out := make(map[string]time.Time, len(a)+len(b))
	for k, v := range a {
		out[k] = v
	}
	for k, v := range b {
		if prev, ok := out[k]; !ok || v.After(prev) {
			out[k] = v
		}
	}
	return out
}

func nonEmptyTombstones(m map[string]time.Time) map[string]time.Time {
	if len(m) == 0 {
		return nil
	}
	return m
}

// ResolveEndpointURL normalizes a user-supplied WebDAV folder or file URL.
// If the URL does not end with ".json", DefaultRemoteFilename is appended cleanly.
func ResolveEndpointURL(raw string) (string, error) {
	trimmed := strings.TrimSpace(raw)
	if trimmed == "" {
		return "", errors.New("WebDAV URL cannot be empty")
	}
	u, err := url.Parse(trimmed)
	if err != nil {
		return "", fmt.Errorf("invalid WebDAV URL: %w", err)
	}
	scheme := strings.ToLower(u.Scheme)
	if scheme != "http" && scheme != "https" {
		return "", errors.New("WebDAV URL must start with http:// or https://")
	}
	if u.Host == "" {
		return "", errors.New("WebDAV URL must include a host")
	}
	if !strings.HasSuffix(strings.ToLower(u.Path), ".json") {
		if !strings.HasSuffix(u.Path, "/") {
			u.Path += "/"
		}
		u.Path += DefaultRemoteFilename
	}
	return u.String(), nil
}

type WebDAVClient struct {
	httpClient *http.Client
}

func NewWebDAVClient(httpClient *http.Client) *WebDAVClient {
	if httpClient == nil {
		httpClient = &http.Client{Timeout: 20 * time.Second}
	}
	return &WebDAVClient{httpClient: httpClient}
}

// TestConnection verifies credentials and reachability without modifying remote data.
func (c *WebDAVClient) TestConnection(ctx context.Context, cfg domain.WebDAVConfig) (string, error) {
	targetURL, err := ResolveEndpointURL(cfg.Endpoint)
	if err != nil {
		return "", err
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, targetURL, nil)
	if err != nil {
		return "", err
	}
	applyAuth(req, cfg)
	resp, err := c.httpClient.Do(req)
	if err != nil {
		return "", fmt.Errorf("WebDAV connection failed: %w", err)
	}
	defer resp.Body.Close()
	_, _ = io.Copy(io.Discard, io.LimitReader(resp.Body, 4096))

	switch {
	case resp.StatusCode == http.StatusUnauthorized || resp.StatusCode == http.StatusForbidden:
		return targetURL, fmt.Errorf("WebDAV authentication failed (HTTP %d)", resp.StatusCode)
	case resp.StatusCode == http.StatusNotFound || resp.StatusCode == http.StatusConflict:
		// 404/409 means server accepted auth; file or parent dir will be created on first sync.
		return targetURL, nil
	case resp.StatusCode >= 200 && resp.StatusCode < 300:
		return targetURL, nil
	default:
		return targetURL, fmt.Errorf("WebDAV unexpected status: HTTP %d", resp.StatusCode)
	}
}

// Sync downloads remote workspace (if present), merges with local via LWW + tombstones,
// and uploads the merged snapshot back to WebDAV.
func (c *WebDAVClient) Sync(
	ctx context.Context,
	cfg domain.WebDAVConfig,
	local domain.WorkspaceData,
	now time.Time,
) (domain.WorkspaceData, SyncResult, error) {
	targetURL, err := ResolveEndpointURL(cfg.Endpoint)
	if err != nil {
		return local, SyncResult{}, err
	}

	remote, existed, err := c.download(ctx, targetURL, cfg)
	if err != nil {
		return local, SyncResult{}, err
	}

	merged := local
	if existed {
		merged = MergeWorkspaces(local, remote, now)
	} else {
		merged = domain.NormalizeWorkspace(local, now)
	}

	localJSON, _ := json.Marshal(local)
	mergedJSON, err := json.MarshalIndent(merged, "", "  ")
	if err != nil {
		return local, SyncResult{}, err
	}
	mergedJSON = append(mergedJSON, '\n')

	mergedCompact, _ := json.Marshal(merged)
	mergedChanged := !bytes.Equal(localJSON, mergedCompact)

	if err := c.uploadWithMkcol(ctx, targetURL, cfg, mergedJSON); err != nil {
		return local, SyncResult{}, err
	}

	return merged, SyncResult{
		SyncedAt:      now,
		RemoteExisted: existed,
		MergedChanged: mergedChanged,
		Uploaded:      true,
		ListsCount:    len(merged.Lists),
		TasksCount:    len(merged.Tasks),
		ResolvedURL:   targetURL,
	}, nil
}

func (c *WebDAVClient) download(ctx context.Context, targetURL string, cfg domain.WebDAVConfig) (domain.WorkspaceData, bool, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, targetURL, nil)
	if err != nil {
		return domain.WorkspaceData{}, false, err
	}
	applyAuth(req, cfg)
	resp, err := c.httpClient.Do(req)
	if err != nil {
		return domain.WorkspaceData{}, false, fmt.Errorf("WebDAV download failed: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode == http.StatusNotFound || resp.StatusCode == http.StatusConflict {
		return domain.WorkspaceData{}, false, nil
	}
	if resp.StatusCode == http.StatusUnauthorized || resp.StatusCode == http.StatusForbidden {
		return domain.WorkspaceData{}, false, fmt.Errorf("WebDAV authentication failed (HTTP %d)", resp.StatusCode)
	}
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return domain.WorkspaceData{}, false, fmt.Errorf("WebDAV download HTTP %d", resp.StatusCode)
	}

	body, err := io.ReadAll(io.LimitReader(resp.Body, 16*1024*1024))
	if err != nil {
		return domain.WorkspaceData{}, false, fmt.Errorf("read WebDAV body: %w", err)
	}
	if len(bytes.TrimSpace(body)) == 0 {
		return domain.WorkspaceData{}, false, nil
	}

	var remote domain.WorkspaceData
	if err := json.Unmarshal(body, &remote); err != nil {
		return domain.WorkspaceData{}, false, fmt.Errorf("invalid remote workspace JSON: %w", err)
	}
	return remote, true, nil
}

func (c *WebDAVClient) uploadWithMkcol(ctx context.Context, targetURL string, cfg domain.WebDAVConfig, payload []byte) error {
	status, err := c.putBytes(ctx, targetURL, cfg, payload)
	if err != nil {
		return err
	}
	if status >= 200 && status < 300 {
		return nil
	}
	// If parent folder doesn't exist yet (409 Conflict / 404 Not Found), try MKCOL on parent then retry PUT once.
	if status == http.StatusConflict || status == http.StatusNotFound {
		if parentURL := parentCollectionURL(targetURL); parentURL != "" {
			_ = c.mkcol(ctx, parentURL, cfg)
			status2, err2 := c.putBytes(ctx, targetURL, cfg, payload)
			if err2 != nil {
				return err2
			}
			if status2 >= 200 && status2 < 300 {
				return nil
			}
			status = status2
		}
	}
	if status == http.StatusUnauthorized || status == http.StatusForbidden {
		return fmt.Errorf("WebDAV authentication failed (HTTP %d)", status)
	}
	return fmt.Errorf("WebDAV upload failed (HTTP %d)", status)
}

func (c *WebDAVClient) putBytes(ctx context.Context, targetURL string, cfg domain.WebDAVConfig, payload []byte) (int, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodPut, targetURL, bytes.NewReader(payload))
	if err != nil {
		return 0, err
	}
	req.Header.Set("Content-Type", "application/json; charset=utf-8")
	applyAuth(req, cfg)
	resp, err := c.httpClient.Do(req)
	if err != nil {
		return 0, fmt.Errorf("WebDAV upload failed: %w", err)
	}
	defer resp.Body.Close()
	_, _ = io.Copy(io.Discard, io.LimitReader(resp.Body, 4096))
	return resp.StatusCode, nil
}

func (c *WebDAVClient) mkcol(ctx context.Context, dirURL string, cfg domain.WebDAVConfig) error {
	req, err := http.NewRequestWithContext(ctx, "MKCOL", dirURL, nil)
	if err != nil {
		return err
	}
	applyAuth(req, cfg)
	resp, err := c.httpClient.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	_, _ = io.Copy(io.Discard, io.LimitReader(resp.Body, 4096))
	return nil
}

func parentCollectionURL(targetURL string) string {
	u, err := url.Parse(targetURL)
	if err != nil {
		return ""
	}
	idx := strings.LastIndex(u.Path, "/")
	if idx <= 0 {
		return ""
	}
	u.Path = u.Path[:idx+1]
	return u.String()
}

func applyAuth(req *http.Request, cfg domain.WebDAVConfig) {
	if cfg.Username != "" || cfg.Password != "" {
		req.SetBasicAuth(cfg.Username, cfg.Password)
	}
	req.Header.Set("User-Agent", "PinTodo/WebDAV")
}
