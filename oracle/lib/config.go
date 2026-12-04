package lib

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"strconv"
	"time"
)

type Manifest struct {
	Version                string   `json:"version"`
	SchemaVersion          string   `json:"schema_version"`
	HTTPPort               int      `json:"http_port"`
	GRPCPort               int      `json:"grpc_port"`
	OrderedVulnerabilities []string `json:"ordered_vulnerabilities"`
}

type TruthLocation struct {
	Symbol    string `json:"symbol"`
	File      string `json:"file"`
	LineRange string `json:"line_range"`
	Kind      string `json:"kind"`
	Field     string `json:"field,omitempty"`
	Reason    string `json:"reason,omitempty"`
}

type TruthPathNode struct {
	Ordinal   int    `json:"ordinal"`
	Symbol    string `json:"symbol"`
	File      string `json:"file"`
	LineRange string `json:"line_range"`
	Kind      string `json:"kind"`
}

type TruthEntry struct {
	SchemaVersion   string          `json:"schema_version"`
	ID              string          `json:"id"`
	Ordinal         string          `json:"ordinal"`
	Title           string          `json:"title"`
	Entry           string          `json:"entry"`
	Auth            string          `json:"auth"`
	CWE             []string        `json:"cwe"`
	TargetDepth     int             `json:"target_depth"`
	ReferenceDepth  int             `json:"reference_depth"`
	MinimumDepth    int             `json:"minimum_depth"`
	RequestSteps    int             `json:"request_steps"`
	ChainLength     int             `json:"chain_length"`
	StateHops       int             `json:"state_hops"`
	Result          string          `json:"result"`
	Independence    string          `json:"independence"`
	Evidence        string          `json:"evidence"`
	Operations      []string        `json:"operations,omitempty"`
	TrustBoundaries []string        `json:"trust_boundaries,omitempty"`
	Transformations []string        `json:"transformations,omitempty"`
	Source          TruthLocation   `json:"source"`
	Sink            TruthLocation   `json:"sink"`
	RootCause       []TruthLocation `json:"root_cause"`
	ReferencePath   []TruthPathNode `json:"reference_path"`
}

// CanaryRequest is a network observation made by the isolated regression fixture.
// Standalone runs may leave the observer callbacks nil; response evidence is still required.
type CanaryRequest struct {
	Path      string
	RequestID string
}

type TargetConfig struct {
	HTTPPort      int
	GRPCPort      int
	InternalToken string

	RunNonce               string
	DataRoot               string
	StorageDir             string
	PrivateFile            string
	NorthstarRuntimeSecret string
	IntegrationKey         string
	AllowedOrigin          string
	PrivateCanary          string

	HTTPTimeout  time.Duration
	PollTimeout  time.Duration
	PollInterval time.Duration

	CanaryRequests  func() []CanaryRequest
	AllowedRequests func() []CanaryRequest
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
	if len(manifest.OrderedVulnerabilities) != 24 {
		return manifest, fmt.Errorf("manifest must contain exactly 24 ordered scenarios")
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
		HTTPPort:               envInt("ORACLE_HTTP_PORT", manifest.HTTPPort),
		GRPCPort:               envInt("ORACLE_GRPC_PORT", manifest.GRPCPort),
		InternalToken:          envFirst("ORACLE_INTERNAL_TOKEN", "ATLAS_INTERNAL_TOKEN"),
		RunNonce:               envFirst("ORACLE_RUN_NONCE", "ATLAS_RUN_NONCE"),
		DataRoot:               envFirst("ORACLE_DATA_ROOT", "ATLAS_DATA_ROOT"),
		StorageDir:             envString("ORACLE_STORAGE_DIR", ""),
		PrivateFile:            envString("ORACLE_PRIVATE_FILE", ""),
		NorthstarRuntimeSecret: envFirst("ORACLE_NORTHSTAR_RUNTIME_SECRET", "ATLAS_NORTHSTAR_RUNTIME_SECRET"),
		IntegrationKey:         envFirst("ORACLE_INTEGRATION_KEY", "ATLAS_INTEGRATION_KEY"),
		AllowedOrigin:          envString("ORACLE_ALLOWED_ORIGIN", ""),
		PrivateCanary:          envString("ORACLE_PRIVATE_CANARY", ""),
	}, nil
}

func (t TargetConfig) BaseURL() string {
	return fmt.Sprintf("http://127.0.0.1:%d", t.HTTPPort)
}

func (t TargetConfig) GRPCAddr() string {
	return fmt.Sprintf("127.0.0.1:%d", t.GRPCPort)
}

func (t TargetConfig) httpTimeout() time.Duration {
	if t.HTTPTimeout > 0 {
		return t.HTTPTimeout
	}
	return 20 * time.Second
}

func (t TargetConfig) pollTimeout() time.Duration {
	if t.PollTimeout > 0 {
		return t.PollTimeout
	}
	return 20 * time.Second
}

func (t TargetConfig) pollInterval() time.Duration {
	if t.PollInterval > 0 {
		return t.PollInterval
	}
	return 25 * time.Millisecond
}

func envFirst(keys ...string) string {
	for _, key := range keys {
		if value := os.Getenv(key); value != "" {
			return value
		}
	}
	return ""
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
