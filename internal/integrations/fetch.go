package integrations

import (
	"context"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/url"
	"strings"
	"time"
)

const maxResponseBytes int64 = 64 * 1024

var probeClient = &http.Client{
	Timeout: 10 * time.Second,
	Transport: &http.Transport{
		DialContext:           (&net.Dialer{Timeout: 5 * time.Second, KeepAlive: 30 * time.Second}).DialContext,
		TLSHandshakeTimeout:   5 * time.Second,
		ResponseHeaderTimeout: 5 * time.Second,
		IdleConnTimeout:       30 * time.Second,
		MaxIdleConns:          32,
		MaxIdleConnsPerHost:   4,
	},
}

func FetchURL(target string) (string, error) {
	body, _, err := fetch(context.Background(), target, "")
	return body, err
}

func fetch(ctx context.Context, target, requestID string) (string, int, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, target, nil)
	if err != nil {
		return "", 0, err
	}
	if requestID != "" {
		req.Header.Set("X-Request-ID", requestID)
	}
	resp, err := probeClient.Do(req)
	if err != nil {
		return "", 0, err
	}
	defer resp.Body.Close()
	data, err := io.ReadAll(io.LimitReader(resp.Body, maxResponseBytes+1))
	if err != nil {
		return "", resp.StatusCode, err
	}
	if int64(len(data)) > maxResponseBytes {
		return "", resp.StatusCode, fmt.Errorf("response exceeds %d bytes", maxResponseBytes)
	}
	return string(data), resp.StatusCode, nil
}

// ValidateTarget checks URL syntax and, when configured, the registered origin.
func ValidateTarget(targetURL, allowOrigin string) error {
	target, err := parseHTTPURL(targetURL)
	if err != nil {
		return err
	}
	if allowOrigin == "" {
		return nil
	}
	allowed, err := parseHTTPURL(allowOrigin)
	if err != nil {
		return fmt.Errorf("invalid allowed origin: %w", err)
	}
	if originKey(target) != originKey(allowed) {
		return errors.New("target origin is not registered for this integration")
	}
	return nil
}

func parseHTTPURL(raw string) (*url.URL, error) {
	parsed, err := url.Parse(raw)
	if err != nil {
		return nil, fmt.Errorf("invalid target URL: %w", err)
	}
	if parsed.Scheme != "http" && parsed.Scheme != "https" {
		return nil, errors.New("target URL must use http or https")
	}
	if parsed.Hostname() == "" || parsed.User != nil {
		return nil, errors.New("target URL must include a host without user information")
	}
	return parsed, nil
}

func originKey(value *url.URL) string {
	port := value.Port()
	if port == "" {
		if value.Scheme == "https" {
			port = "443"
		} else {
			port = "80"
		}
	}
	return value.Scheme + "://" + strings.ToLower(net.JoinHostPort(value.Hostname(), port))
}
