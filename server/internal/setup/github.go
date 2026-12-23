package setup

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"time"
)

const (
	dataRepo         = "accordbible/data"
	customDataRepo   = "accordbible/data_custom"
	podcastRepo      = "eliranwong/biblematedata-podcast"
	workspaceRepo    = "accordbible/agents"
	branchMain       = "main"
	dataPrefix       = "accordbible/data/"
	customDataPrefix = "biblemate/data_custom/"
	userAgent        = "AccordBible"
)

type tokenCtxKey struct{}

// WithToken attaches a GitHub Fine-grained PAT to ctx for private repository requests.
func WithToken(ctx context.Context, token string) context.Context {
	token = strings.TrimSpace(token)
	if token == "" {
		return ctx
	}
	return context.WithValue(ctx, tokenCtxKey{}, token)
}

func tokenFromContext(ctx context.Context) string {
	if ctx == nil {
		return ""
	}
	if v, ok := ctx.Value(tokenCtxKey{}).(string); ok {
		return v
	}
	return ""
}

var partName = regexp.MustCompile(`^(.*\.zip)(?:\.part(\d+))?$`)

type blob struct {
	Path string
	SHA  string
	Size int64
}

type archive struct {
	ZipRel string
	Parts  []blob
}

var ghClient = &http.Client{
	Transport: &http.Transport{
		Proxy:                 http.ProxyFromEnvironment,
		ResponseHeaderTimeout: 30 * time.Second,
		IdleConnTimeout:       30 * time.Second,
	},
	CheckRedirect: func(req *http.Request, via []*http.Request) error {
		if len(via) >= 10 {
			return fmt.Errorf("stopped after 10 redirects")
		}
		if len(via) > 0 && req.URL.Host != via[0].URL.Host {
			req.Header.Del("Authorization")
		}
		return nil
	},
}

func ghRequest(ctx context.Context, method, rawURL string) (*http.Request, error) {
	req, err := http.NewRequestWithContext(ctx, method, rawURL, nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("User-Agent", userAgent)
	req.Header.Set("Accept", "application/vnd.github+json")
	if token := tokenFromContext(ctx); token != "" {
		req.Header.Set("Authorization", "Bearer "+token)
	} else if token := os.Getenv("GITHUB_TOKEN"); token != "" {
		req.Header.Set("Authorization", "Bearer "+token)
	} else if token := os.Getenv("GH_TOKEN"); token != "" {
		req.Header.Set("Authorization", "Bearer "+token)
	}
	return req, nil
}

type treeItem struct {
	Path string `json:"path"`
	Type string `json:"type"`
	SHA  string `json:"sha"`
	Size int64  `json:"size"`
}

type treeResponse struct {
	Truncated bool       `json:"truncated"`
	Tree      []treeItem `json:"tree"`
}

func listBlobs(ctx context.Context, repo, rev string) ([]blob, error) {
	var out []blob
	err := walkTree(ctx, repo, rev, "", &out)
	if err != nil {
		return nil, err
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Path < out[j].Path })
	return out, nil
}

func walkTree(ctx context.Context, repo, rev, prefix string, out *[]blob) error {
	raw := fmt.Sprintf("https://api.github.com/repos/%s/git/trees/%s?recursive=1", repo, url.PathEscape(rev))
	body, err := getJSON(ctx, raw)
	if err != nil {
		return err
	}
	var tree treeResponse
	if err := decodeJSON(body, &tree); err != nil {
		return err
	}
	if !tree.Truncated {
		for _, item := range tree.Tree {
			if item.Type != "blob" {
				continue
			}
			path := item.Path
			if prefix != "" {
				path = prefix + "/" + path
			}
			*out = append(*out, blob{Path: path, SHA: item.SHA, Size: item.Size})
		}
		return nil
	}
	// A truncated recursive listing is walked one directory at a time.
	raw = fmt.Sprintf("https://api.github.com/repos/%s/git/trees/%s", repo, url.PathEscape(rev))
	body, err = getJSON(ctx, raw)
	if err != nil {
		return err
	}
	tree = treeResponse{}
	if err := decodeJSON(body, &tree); err != nil {
		return err
	}
	for _, item := range tree.Tree {
		path := item.Path
		if prefix != "" {
			path = prefix + "/" + path
		}
		switch item.Type {
		case "blob":
			*out = append(*out, blob{Path: path, SHA: item.SHA, Size: item.Size})
		case "tree":
			if err := walkTree(ctx, repo, item.SHA, path, out); err != nil {
				return err
			}
		}
	}
	return nil
}

func groupArchives(blobs []blob, prefix string) []archive {
	grouped := map[string][]blob{}
	var order []string
	for _, item := range blobs {
		if prefix != "" && !strings.HasPrefix(item.Path, prefix) {
			continue
		}
		rel := strings.TrimPrefix(item.Path, prefix)
		m := partName.FindStringSubmatch(rel)
		if m == nil {
			continue
		}
		zipRel := m[1]
		if _, ok := grouped[zipRel]; !ok {
			order = append(order, zipRel)
		}
		grouped[zipRel] = append(grouped[zipRel], item)
	}
	sort.Strings(order)
	out := make([]archive, 0, len(order))
	for _, zipRel := range order {
		parts := grouped[zipRel]
		sort.Slice(parts, func(i, j int) bool {
			return partNumber(strings.TrimPrefix(parts[i].Path, prefix)) < partNumber(strings.TrimPrefix(parts[j].Path, prefix))
		})
		out = append(out, archive{ZipRel: zipRel, Parts: parts})
	}
	return out
}

func partNumber(rel string) int {
	m := partName.FindStringSubmatch(rel)
	if m == nil || m[2] == "" {
		return 0
	}
	n, _ := strconv.Atoi(m[2])
	return n
}

func archiveSig(parts []blob) signature {
	sig := signature{List: true, Parts: make([]string, len(parts))}
	for i, part := range parts {
		sig.Parts[i] = part.SHA
	}
	return sig
}

func downloadTo(ctx context.Context, repo, branch, blobPath, dest string, onBytes func(written, total int64)) error {
	var last error
	for attempt := 1; attempt <= 3; attempt++ {
		if err := ctx.Err(); err != nil {
			return err
		}
		last = downloadOnce(ctx, repo, branch, blobPath, dest, onBytes)
		if last == nil {
			return nil
		}
		if attempt == 3 {
			break
		}
		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-time.After(time.Duration(attempt) * 2 * time.Second):
		}
	}
	return last
}

func downloadOnce(ctx context.Context, repo, branch, blobPath, dest string, onBytes func(written, total int64)) error {
	parts := strings.Split(blobPath, "/")
	for i, part := range parts {
		parts[i] = url.PathEscape(part)
	}
	raw := fmt.Sprintf("https://raw.githubusercontent.com/%s/%s/%s", repo, branch, strings.Join(parts, "/"))
	req, err := ghRequest(ctx, http.MethodGet, raw)
	if err != nil {
		return err
	}
	resp, err := ghClient.Do(req)
	if err != nil {
		return err
	}
	if resp.StatusCode != http.StatusOK && tokenFromContext(ctx) != "" {
		resp.Body.Close()
		apiURL := fmt.Sprintf("https://api.github.com/repos/%s/contents/%s?ref=%s", repo, strings.Join(parts, "/"), url.QueryEscape(branch))
		req, err = ghRequest(ctx, http.MethodGet, apiURL)
		if err != nil {
			return err
		}
		req.Header.Set("Accept", "application/vnd.github.raw+json")
		resp, err = ghClient.Do(req)
		if err != nil {
			return err
		}
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("download %s: %s", blobPath, resp.Status)
	}
	if err := os.MkdirAll(filepathDir(dest), 0o755); err != nil {
		return err
	}
	tmp := dest + ".partial"
	f, err := os.Create(tmp)
	if err != nil {
		return err
	}
	buf := make([]byte, 64*1024)
	var written int64
	total := resp.ContentLength
	for {
		n, rerr := resp.Body.Read(buf)
		if n > 0 {
			if _, werr := f.Write(buf[:n]); werr != nil {
				f.Close()
				os.Remove(tmp)
				return werr
			}
			written += int64(n)
			if onBytes != nil {
				onBytes(written, total)
			}
		}
		if rerr == io.EOF {
			break
		}
		if rerr != nil {
			f.Close()
			os.Remove(tmp)
			return rerr
		}
	}
	if err := f.Close(); err != nil {
		os.Remove(tmp)
		return err
	}
	return os.Rename(tmp, dest)
}

func getJSON(ctx context.Context, rawURL string) ([]byte, error) {
	req, err := ghRequest(ctx, http.MethodGet, rawURL)
	if err != nil {
		return nil, err
	}
	resp, err := ghClient.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	body, err := io.ReadAll(io.LimitReader(resp.Body, 80<<20))
	if err != nil {
		return nil, err
	}
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("github %s: %s", rawURL, resp.Status)
	}
	return body, nil
}

func decodeJSON(body []byte, dest any) error {
	return json.Unmarshal(body, dest)
}

func fetchRepoFile(ctx context.Context, repo, branch, filePath string) ([]byte, error) {
	parts := strings.Split(filePath, "/")
	for i, part := range parts {
		parts[i] = url.PathEscape(part)
	}
	raw := fmt.Sprintf("https://raw.githubusercontent.com/%s/%s/%s", repo, branch, strings.Join(parts, "/"))
	req, err := ghRequest(ctx, http.MethodGet, raw)
	if err != nil {
		return nil, err
	}
	resp, err := ghClient.Do(req)
	if err != nil {
		return nil, err
	}
	if resp.StatusCode != http.StatusOK && tokenFromContext(ctx) != "" {
		resp.Body.Close()
		apiURL := fmt.Sprintf("https://api.github.com/repos/%s/contents/%s?ref=%s", repo, strings.Join(parts, "/"), url.QueryEscape(branch))
		req, err = ghRequest(ctx, http.MethodGet, apiURL)
		if err != nil {
			return nil, err
		}
		req.Header.Set("Accept", "application/vnd.github.raw+json")
		resp, err = ghClient.Do(req)
		if err != nil {
			return nil, err
		}
	}
	defer resp.Body.Close()
	body, err := io.ReadAll(io.LimitReader(resp.Body, 4<<20))
	if err != nil {
		return nil, err
	}
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("fetch %s/%s: %s", repo, filePath, resp.Status)
	}
	return body, nil
}

func filepathDir(path string) string {
	i := strings.LastIndex(path, string(os.PathSeparator))
	if i < 0 {
		return "."
	}
	return path[:i]
}
