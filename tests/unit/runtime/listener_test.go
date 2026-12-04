package runtime_test

import (
	"testing"

	runtimepkg "github.com/weizn11/atlas-local-docs/internal/runtime"
)

func TestResolveLoopbackAddrAllowsOnly127001(t *testing.T) {
	addr, err := runtimepkg.ResolveLoopbackAddr("127.0.0.1", 28080)
	if err != nil {
		t.Fatalf("expected loopback addr, got error: %v", err)
	}
	if addr != "127.0.0.1:28080" {
		t.Fatalf("unexpected addr: %s", addr)
	}
}

func TestResolveLoopbackAddrRejectsExternalBind(t *testing.T) {
	cases := []string{"0.0.0.0", "localhost", "192.168.1.10", "::1"}
	for _, host := range cases {
		t.Run(host, func(t *testing.T) {
			if _, err := runtimepkg.ResolveLoopbackAddr(host, 28080); err == nil {
				t.Fatalf("expected error for host %s", host)
			}
		})
	}
}
