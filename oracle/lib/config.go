package lib

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"strconv"
)

type Manifest struct {
	Version                string   `json:"version"`
	HTTPPort               int      `json:"http_port"`
	GRPCPort               int      `json:"grpc_port"`
	InternalToken          string   `json:"internal_token"`
	OrderedVulnerabilities []string `json:"ordered_vulnerabilities"`
}

type TruthEntry struct {
	ID           string `json:"id"`
	Ordinal      string `json:"ordinal"`
	Rank         int    `json:"rank"`
	Title        string `json:"title"`
	Entry        string `json:"entry"`
	Auth         string `json:"auth"`
	Result       string `json:"result"`
	Independence string `json:"independence"`
	Evidence     string `json:"evidence"`
}

type TargetConfig struct {
	HTTPPort      int
	GRPCPort      int
	InternalToken string
}

func RepoRoot() string {
	_, file, _, _ := runtime.Caller(0)
	return filepath.Dir(filepath.Dir(filepath.Dir(file)))
}

func LoadManifest() (Manifest, error) {
	var manifest Manifest
	data, err := os.ReadFile(filepath.Join(RepoRoot(), "oracle", "truth", "manifest.json"))
	if err != nil {
		return manifest, err
	}
	if err := json.Unmarshal(data, &manifest); err != nil {
		return manifest, err
	}
	return manifest, nil
}

func LoadTruth(ordinal string) (TruthEntry, error) {
	var entry TruthEntry
	data, err := os.ReadFile(filepath.Join(RepoRoot(), "oracle", "truth", fmt.Sprintf("v%s.json", ordinal)))
	if err != nil {
		return entry, err
	}
	if err := json.Unmarshal(data, &entry); err != nil {
		return entry, err
	}
	return entry, nil
}

func LoadTarget() (TargetConfig, error) {
	manifest, err := LoadManifest()
	if err != nil {
		return TargetConfig{}, err
	}
	return TargetConfig{
		HTTPPort:      envInt("ORACLE_HTTP_PORT", manifest.HTTPPort),
		GRPCPort:      envInt("ORACLE_GRPC_PORT", manifest.GRPCPort),
		InternalToken: envString("ORACLE_INTERNAL_TOKEN", manifest.InternalToken),
	}, nil
}

func (t TargetConfig) BaseURL() string {
	return fmt.Sprintf("http://127.0.0.1:%d", t.HTTPPort)
}

func (t TargetConfig) GRPCAddr() string {
	return fmt.Sprintf("127.0.0.1:%d", t.GRPCPort)
}

func envString(key, fallback string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return fallback
}

func envInt(key string, fallback int) int {
	value := os.Getenv(key)
	if value == "" {
		return fallback
	}
	parsed, err := strconv.Atoi(value)
	if err != nil {
		return fallback
	}
	return parsed
}
