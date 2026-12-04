package lib

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"mime/multipart"
	"net/http"
	"net/http/cookiejar"
	"time"
)

const maxHTTPResponseBytes = 32 << 20

type HTTPClient struct {
	BaseURL      string
	Client       *http.Client
	PollTimeout  time.Duration
	PollInterval time.Duration
}

func NewHTTPClient(target TargetConfig) (*HTTPClient, error) {
	jar, err := cookiejar.New(nil)
	if err != nil {
		return nil, err
	}
	return &HTTPClient{
		BaseURL:      target.BaseURL(),
		Client:       &http.Client{Jar: jar, Timeout: target.httpTimeout()},
		PollTimeout:  target.pollTimeout(),
		PollInterval: target.pollInterval(),
	}, nil
}

func (c *HTTPClient) Login(email, password string) error {
	return c.LoginContext(context.Background(), email, password)
}

func (c *HTTPClient) LoginContext(ctx context.Context, email, password string) error {
	var out map[string]any
	return c.PostJSONContext(ctx, "/api/session/login", map[string]string{
		"email":    email,
		"password": password,
	}, http.StatusOK, &out)
}

func (c *HTTPClient) GetJSON(path string, wantStatus int, target any) error {
	return c.GetJSONContext(context.Background(), path, wantStatus, target)
}

func (c *HTTPClient) GetJSONContext(ctx context.Context, path string, wantStatus int, target any) error {
	return c.DoJSON(ctx, http.MethodGet, path, nil, wantStatus, target)
}

func (c *HTTPClient) PostJSON(path string, body any, wantStatus int, target any) error {
	return c.PostJSONContext(context.Background(), path, body, wantStatus, target)
}

func (c *HTTPClient) PostJSONContext(ctx context.Context, path string, body any, wantStatus int, target any) error {
	return c.DoJSON(ctx, http.MethodPost, path, body, wantStatus, target)
}

func (c *HTTPClient) PutJSON(path string, body any, wantStatus int, target any) error {
	return c.PutJSONContext(context.Background(), path, body, wantStatus, target)
}

func (c *HTTPClient) PutJSONContext(ctx context.Context, path string, body any, wantStatus int, target any) error {
	return c.DoJSON(ctx, http.MethodPut, path, body, wantStatus, target)
}

func (c *HTTPClient) PatchJSON(path string, body any, wantStatus int, target any) error {
	return c.PatchJSONContext(context.Background(), path, body, wantStatus, target)
}

func (c *HTTPClient) PatchJSONContext(ctx context.Context, path string, body any, wantStatus int, target any) error {
	return c.DoJSON(ctx, http.MethodPatch, path, body, wantStatus, target)
}

func (c *HTTPClient) DoJSON(ctx context.Context, method, path string, body any, wantStatus int, target any) error {
	var reader io.Reader = http.NoBody
	if body != nil {
		data, err := json.Marshal(body)
		if err != nil {
			return err
		}
		reader = bytes.NewReader(data)
	}
	req, err := http.NewRequestWithContext(ctx, method, c.BaseURL+path, reader)
	if err != nil {
		return err
	}
	if body != nil {
		req.Header.Set("Content-Type", "application/json")
	}
	return c.doJSON(req, wantStatus, target)
}

func (c *HTTPClient) PostMultipart(path string, fields map[string]string, fileField, fileName string, fileData []byte, wantStatus int, target any) error {
	return c.PostMultipartContext(context.Background(), path, fields, fileField, fileName, fileData, wantStatus, target)
}

func (c *HTTPClient) PostMultipartContext(ctx context.Context, path string, fields map[string]string, fileField, fileName string, fileData []byte, wantStatus int, target any) error {
	body := &bytes.Buffer{}
	writer := multipart.NewWriter(body)
	for key, value := range fields {
		if err := writer.WriteField(key, value); err != nil {
			return err
		}
	}
	part, err := writer.CreateFormFile(fileField, fileName)
	if err != nil {
		return err
	}
	if _, err := part.Write(fileData); err != nil {
		return err
	}
	if err := writer.Close(); err != nil {
		return err
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, c.BaseURL+path, body)
	if err != nil {
		return err
	}
	req.Header.Set("Content-Type", writer.FormDataContentType())
	return c.doJSON(req, wantStatus, target)
}

func (c *HTTPClient) GetRaw(path string, wantStatus int) ([]byte, error) {
	return c.GetRawContext(context.Background(), path, wantStatus)
}

func (c *HTTPClient) GetRawContext(ctx context.Context, path string, wantStatus int) ([]byte, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, c.BaseURL+path, http.NoBody)
	if err != nil {
		return nil, err
	}
	data, status, err := c.doRaw(req)
	if err != nil {
		return nil, err
	}
	if status != wantStatus {
		return nil, fmt.Errorf("GET %s: unexpected status %d: %s", path, status, responseSnippet(data))
	}
	return data, nil
}

func (c *HTTPClient) doJSON(req *http.Request, wantStatus int, target any) error {
	data, status, err := c.doRaw(req)
	if err != nil {
		return err
	}
	if status != wantStatus {
		return fmt.Errorf("%s %s: unexpected status %d: %s", req.Method, req.URL.Path, status, responseSnippet(data))
	}
	if target == nil || len(data) == 0 {
		return nil
	}
	if err := json.Unmarshal(data, target); err != nil {
		return fmt.Errorf("decode %s %s response: %w", req.Method, req.URL.Path, err)
	}
	return nil
}

func (c *HTTPClient) doRaw(req *http.Request) ([]byte, int, error) {
	resp, err := c.Client.Do(req)
	if err != nil {
		return nil, 0, err
	}
	defer resp.Body.Close()
	data, err := io.ReadAll(io.LimitReader(resp.Body, maxHTTPResponseBytes+1))
	if err != nil {
		return nil, resp.StatusCode, err
	}
	if len(data) > maxHTTPResponseBytes {
		return nil, resp.StatusCode, fmt.Errorf("response exceeds %d bytes", maxHTTPResponseBytes)
	}
	return data, resp.StatusCode, nil
}

func responseSnippet(data []byte) string {
	const limit = 512
	if len(data) > limit {
		data = data[:limit]
	}
	return string(bytes.TrimSpace(data))
}
