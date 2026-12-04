package config

import (
	"crypto/rand"
	"encoding/hex"
	"fmt"
	"os"
	"path/filepath"
)

type Config struct {
	HTTPPort                   int
	GRPCPort                   int
	BindHost                   string
	DataRoot                   string
	DBPath                     string
	UploadsDir                 string
	StorageDir                 string
	ExportsDir                 string
	TmpDir                     string
	InternalToken              string
	IntegrationKey             string
	DeploymentID               string
	IntegrationBootstrapSecret string
	PartnerOrigin              string
}

func Default() Config {
	root := "var"
	return Config{
		HTTPPort:                   DefaultHTTPPort,
		GRPCPort:                   DefaultGRPCPort,
		BindHost:                   "127.0.0.1",
		DataRoot:                   root,
		DBPath:                     filepath.Join(root, "app.db"),
		UploadsDir:                 filepath.Join(root, "uploads"),
		StorageDir:                 filepath.Join(root, "storage"),
		ExportsDir:                 filepath.Join(root, "exports"),
		TmpDir:                     filepath.Join(root, "tmp"),
		InternalToken:              runtimeSecret("ATLAS_INTERNAL_TOKEN"),
		IntegrationKey:             runtimeSecret("ATLAS_INTEGRATION_KEY"),
		DeploymentID:               runtimeSecret("ATLAS_DEPLOYMENT_ID"),
		IntegrationBootstrapSecret: runtimeSecret("ATLAS_INTEGRATION_BOOTSTRAP_SECRET"),
		PartnerOrigin:              os.Getenv("ATLAS_PARTNER_ORIGIN"),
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
