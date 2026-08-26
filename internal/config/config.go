package config

import (
	"fmt"
	"path/filepath"
)

type Config struct {
	HTTPPort      int
	GRPCPort      int
	BindHost      string
	DataRoot      string
	DBPath        string
	UploadsDir    string
	StorageDir    string
	ExportsDir    string
	TmpDir        string
	InternalToken string
}

func Default() Config {
	root := "var"
	return Config{
		HTTPPort:      DefaultHTTPPort,
		GRPCPort:      DefaultGRPCPort,
		BindHost:      "127.0.0.1",
		DataRoot:      root,
		DBPath:        filepath.Join(root, "app.db"),
		UploadsDir:    filepath.Join(root, "uploads"),
		StorageDir:    filepath.Join(root, "storage"),
		ExportsDir:    filepath.Join(root, "exports"),
		TmpDir:        filepath.Join(root, "tmp"),
		InternalToken: "vt-internal-local-token",
	}
}

func (c Config) BaseURL() string {
	return fmt.Sprintf("http://%s:%d", c.BindHost, c.HTTPPort)
}
