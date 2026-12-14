package crawler

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
)

// CloudflareRenderer calls an endpoint compatible with PHP's renderer gateway.
// The service owns browser sandboxing and network isolation.
type CloudflareRenderer struct {
	Endpoint        string
	Client          *http.Client
	Headers         http.Header
	MaxResponseSize int64
}

func (r CloudflareRenderer) Render(ctx context.Context, u string) ([]byte, error) {
	body, _, err := r.RenderFinalURL(ctx, u)
	return body, err
}

// RenderFinalURL also returns the response's optional "url" field, the URL
// the browser ended at.
func (r CloudflareRenderer) RenderFinalURL(ctx context.Context, u string) ([]byte, string, error) {
	body, err := json.Marshal(map[string]string{"url": u})
	if err != nil {
		return nil, "", err
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, r.Endpoint, bytes.NewReader(body))
	if err != nil {
		return nil, "", err
	}
	req.Header = r.Headers.Clone()
	if req.Header == nil {
		req.Header = make(http.Header)
	}
	req.Header.Set("Content-Type", "application/json")
	client := r.Client
	if client == nil {
		client = NewHTTPClient()
	}
	res, err := client.Do(req)
	if err != nil {
		return nil, "", err
	}
	defer res.Body.Close()
	if res.StatusCode < 200 || res.StatusCode >= 300 {
		return nil, "", fmt.Errorf("renderer HTTP %d", res.StatusCode)
	}
	limit := r.MaxResponseSize
	if limit == 0 {
		limit = 2 * 1024 * 1024
	}
	if limit < 0 {
		return nil, "", fmt.Errorf("renderer response size must be nonnegative")
	}
	b, err := io.ReadAll(io.LimitReader(res.Body, limit+1))
	if err != nil {
		return nil, "", err
	}
	if int64(len(b)) > limit {
		return nil, "", fmt.Errorf("renderer response exceeds %d bytes", limit)
	}
	var data struct {
		Content string `json:"content"`
		URL     string `json:"url"`
	}
	if err = json.Unmarshal(b, &data); err != nil {
		return nil, "", err
	}
	return []byte(data.Content), data.URL, nil
}
