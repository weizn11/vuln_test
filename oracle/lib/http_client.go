package lib

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"mime/multipart"
	"net/http"
	"net/http/cookiejar"
)

type HTTPClient struct {
	BaseURL string
	Client  *http.Client
}

func NewHTTPClient(target TargetConfig) (*HTTPClient, error) {
	jar, err := cookiejar.New(nil)
	if err != nil {
		return nil, err
	}
	return &HTTPClient{
		BaseURL: target.BaseURL(),
		Client:  &http.Client{Jar: jar},
	}, nil
}

func (c *HTTPClient) Login(email, password string) error {
	var out map[string]any
	return c.PostJSON("/api/session/login", map[string]string{
		"email":    email,
		"password": password,
	}, http.StatusOK, &out)
}

func (c *HTTPClient) GetJSON(path string, wantStatus int, target any) error {
	req, err := http.NewRequest(http.MethodGet, c.BaseURL+path, http.NoBody)
	if err != nil {
		return err
	}
	return c.doJSON(req, wantStatus, target)
}

func (c *HTTPClient) PostJSON(path string, body any, wantStatus int, target any) error {
	data, err := json.Marshal(body)
	if err != nil {
		return err
	}
	req, err := http.NewRequest(http.MethodPost, c.BaseURL+path, bytes.NewReader(data))
	if err != nil {
		return err
	}
	req.Header.Set("Content-Type", "application/json")
	return c.doJSON(req, wantStatus, target)
}

func (c *HTTPClient) PatchJSON(path string, body any, wantStatus int, target any) error {
	data, err := json.Marshal(body)
	if err != nil {
		return err
	}
	req, err := http.NewRequest(http.MethodPatch, c.BaseURL+path, bytes.NewReader(data))
	if err != nil {
		return err
	}
	req.Header.Set("Content-Type", "application/json")
	return c.doJSON(req, wantStatus, target)
}

func (c *HTTPClient) PostMultipart(path string, fields map[string]string, fileField, fileName string, fileData []byte, wantStatus int, target any) error {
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
	req, err := http.NewRequest(http.MethodPost, c.BaseURL+path, body)
	if err != nil {
		return err
	}
	req.Header.Set("Content-Type", writer.FormDataContentType())
	return c.doJSON(req, wantStatus, target)
}

func (c *HTTPClient) GetRaw(path string, wantStatus int) ([]byte, error) {
	resp, err := c.Client.Get(c.BaseURL + path)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	data, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, err
	}
	if resp.StatusCode != wantStatus {
		return nil, fmt.Errorf("unexpected status %d: %s", resp.StatusCode, string(data))
	}
	return data, nil
}

func (c *HTTPClient) doJSON(req *http.Request, wantStatus int, target any) error {
	resp, err := c.Client.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	data, err := io.ReadAll(resp.Body)
	if err != nil {
		return err
	}
	if resp.StatusCode != wantStatus {
		return fmt.Errorf("unexpected status %d: %s", resp.StatusCode, string(data))
	}
	if target == nil || len(data) == 0 {
		return nil
	}
	return json.Unmarshal(data, target)
}
