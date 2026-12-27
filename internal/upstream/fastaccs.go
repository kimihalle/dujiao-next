package upstream

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"time"
)

const fastAccsResponseLimit = 64 << 20

// FastAccsClient 调用 Fast accs shop 的 API。API Key 只保存在后端连接的加密字段中。
type FastAccsClient struct {
	baseURL string
	apiKey  string
	client  *http.Client
}

// NewFastAccsClient 创建供应商 API 客户端。baseURL 可传站点域名或完整 /api/v1 地址。
func NewFastAccsClient(baseURL, apiKey string) *FastAccsClient {
	baseURL = strings.TrimRight(strings.TrimSpace(baseURL), "/")
	if !strings.HasSuffix(baseURL, "/api/v1") {
		baseURL += "/api/v1"
	}
	return &FastAccsClient{
		baseURL: baseURL,
		apiKey:  apiKey,
		client: &http.Client{
			Timeout: 45 * time.Second,
			// 不跟随重定向，避免把供应商密钥发送到另一台主机。
			CheckRedirect: func(_ *http.Request, _ []*http.Request) error { return http.ErrUseLastResponse },
		},
	}
}

// Request 发送一条已由调用方构造并校验过路径的 API 请求。
func (c *FastAccsClient) Request(ctx context.Context, method, endpoint string, query url.Values, payload json.RawMessage) ([]byte, string, error) {
	if c == nil || strings.TrimSpace(c.apiKey) == "" {
		return nil, "", fmt.Errorf("fast accs API key is not configured")
	}
	endpoint = "/" + strings.TrimLeft(endpoint, "/")
	requestURL := c.baseURL + endpoint
	if len(query) > 0 {
		requestURL += "?" + query.Encode()
	}

	var body io.Reader
	if len(payload) > 0 && string(payload) != "null" {
		body = bytes.NewReader(payload)
	}
	req, err := http.NewRequestWithContext(ctx, method, requestURL, body)
	if err != nil {
		return nil, "", err
	}
	req.Header.Set("X-Api-Key", c.apiKey)
	req.Header.Set("Accept", "application/json, application/zip, application/octet-stream")
	if body != nil {
		req.Header.Set("Content-Type", "application/json")
	}

	resp, err := c.client.Do(req)
	if err != nil {
		return nil, "", fmt.Errorf("fast accs request failed: %w", err)
	}
	defer resp.Body.Close()

	data, err := io.ReadAll(io.LimitReader(resp.Body, fastAccsResponseLimit+1))
	if err != nil {
		return nil, "", fmt.Errorf("read fast accs response: %w", err)
	}
	if len(data) > fastAccsResponseLimit {
		return nil, "", fmt.Errorf("fast accs response exceeds %d bytes", fastAccsResponseLimit)
	}
	contentType := resp.Header.Get("Content-Type")
	if resp.StatusCode < http.StatusOK || resp.StatusCode >= http.StatusMultipleChoices {
		return nil, contentType, &upstreamHTTPError{
			Status: resp.StatusCode,
			Body:   strings.TrimSpace(string(data)),
		}
	}
	return data, contentType, nil
}
