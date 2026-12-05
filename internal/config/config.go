package config

import (
	"crypto/rand"
	"encoding/hex"
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"strings"
)

type Config struct {
	HTTPPort                   int
	GRPCPort                   int
	BindHost                   string
	DataRoot                   string
	DBPath                     string
	UploadsDir                 string
	SharedLibraryDir           string
	StorageDir                 string
	ExportsDir                 string
	TmpDir                     string
	InternalToken              string
	IntegrationKey             string
	DeploymentID               string
	IntegrationBootstrapSecret string
	PartnerOrigin              string
	TrustedProxies             []string
	CapacityLimit              int
	CapacityInspectorURL       string
}

func Default() Config {
	root := "var"
	sharedLibraryDir := os.Getenv("ATLAS_SHARED_LIBRARY_DIR")
	if sharedLibraryDir == "" {
		sharedLibraryDir = filepath.Join(root, "library")
	}
	capacityLimit, _ := strconv.Atoi(os.Getenv("ATLAS_CAPACITY_LIMIT"))
	if capacityLimit <= 0 {
		capacityLimit = 4
	}
	trustedProxies := strings.FieldsFunc(os.Getenv("ATLAS_TRUSTED_PROXIES"), func(r rune) bool { return r == ',' })
	return Config{
		HTTPPort:                   DefaultHTTPPort,
		GRPCPort:                   DefaultGRPCPort,
		BindHost:                   "127.0.0.1",
		DataRoot:                   root,
		DBPath:                     filepath.Join(root, "app.db"),
		UploadsDir:                 filepath.Join(root, "uploads"),
		SharedLibraryDir:           sharedLibraryDir,
		StorageDir:                 filepath.Join(root, "storage"),
		ExportsDir:                 filepath.Join(root, "exports"),
		TmpDir:                     filepath.Join(root, "tmp"),
		InternalToken:              runtimeSecret("ATLAS_INTERNAL_TOKEN"),
		IntegrationKey:             runtimeSecret("ATLAS_INTEGRATION_KEY"),
		DeploymentID:               runtimeSecret("ATLAS_DEPLOYMENT_ID"),
		IntegrationBootstrapSecret: runtimeSecret("ATLAS_INTEGRATION_BOOTSTRAP_SECRET"),
		PartnerOrigin:              os.Getenv("ATLAS_PARTNER_ORIGIN"),
		TrustedProxies:             trustedProxies,
		CapacityLimit:              capacityLimit,
		CapacityInspectorURL:       os.Getenv("ATLAS_CAPACITY_INSPECTOR_URL"),
	}
}

func runtimeSecret(envKey string) string {
	if value := os.Getenv(envKey); value != "" {
		return value
	}
	data := make([]byte, 32)
	if _, err := rand.Read(data); err != nil {
		panic(fmt.Sprintf("generate runtime secret: %v", err))
	}
	return hex.EncodeToString(data)
}

func (c Config) BaseURL() string {
	return fmt.Sprintf("http://%s:%d", c.BindHost, c.HTTPPort)
}
