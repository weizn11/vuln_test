package config

import "testing"

func TestDefaultUsesNonStandardPorts(t *testing.T) {
	cfg := Default()

	if cfg.HTTPPort != 28080 {
		t.Fatalf("HTTPPort = %d, want 28080", cfg.HTTPPort)
	}
	if cfg.GRPCPort != 29090 {
		t.Fatalf("GRPCPort = %d, want 29090", cfg.GRPCPort)
	}
}
