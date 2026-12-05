package httpx

import (
	"errors"
	"testing"
)

func TestClientIP(t *testing.T) {
	tests := []struct {
		name         string
		remoteAddr   string
		forwardedFor string
		want         string
	}{
		{name: "first forwarded address", remoteAddr: "192.0.2.10:8080", forwardedFor: " 10.20.30.40 , 192.0.2.10", want: "10.20.30.40"},
		{name: "remote host", remoteAddr: " 192.0.2.25:4321 ", want: "192.0.2.25"},
		{name: "remote IPv6 host", remoteAddr: "[2001:db8::10]:443", want: "2001:db8::10"},
		{name: "remote address without port", remoteAddr: "192.0.2.30", want: "192.0.2.30"},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			got, err := ClientIP(test.remoteAddr, test.forwardedFor)
			if err != nil {
				t.Fatal(err)
			}
			if got != test.want {
				t.Fatalf("ClientIP() = %q, want %q", got, test.want)
			}
		})
	}
}

func TestClientIPRejectsInvalidAddresses(t *testing.T) {
	for _, test := range []struct {
		remoteAddr   string
		forwardedFor string
	}{
		{remoteAddr: "not-an-address:1234"},
		{remoteAddr: "192.0.2.10:1234", forwardedFor: "unknown, 192.0.2.10"},
		{remoteAddr: "192.0.2.10:1234", forwardedFor: " , 192.0.2.10"},
	} {
		if _, err := ClientIP(test.remoteAddr, test.forwardedFor); !errors.Is(err, ErrInvalidClientAddress) {
			t.Fatalf("ClientIP(%q, %q) error = %v", test.remoteAddr, test.forwardedFor, err)
		}
	}
}

func TestTrustedClientIP(t *testing.T) {
	tests := []struct {
		name         string
		remoteAddr   string
		forwardedFor string
		trusted      []string
		want         string
	}{
		{name: "trusted CIDR", remoteAddr: "192.0.2.10:8080", forwardedFor: "10.0.0.8, 192.0.2.10", trusted: []string{"192.0.2.0/24"}, want: "10.0.0.8"},
		{name: "trusted IP", remoteAddr: "192.0.2.11:8080", forwardedFor: "172.16.1.8", trusted: []string{"192.0.2.11"}, want: "172.16.1.8"},
		{name: "trusted socket", remoteAddr: "127.0.0.1:41080", forwardedFor: "10.0.0.9", trusted: []string{"127.0.0.1:41080"}, want: "10.0.0.9"},
		{name: "trusted peer without forwarding", remoteAddr: "192.0.2.12:8080", trusted: []string{"192.0.2.0/24"}, want: "192.0.2.12"},
		{name: "direct peer without forwarding", remoteAddr: "203.0.113.20:8080", want: "203.0.113.20"},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			got, err := TrustedClientIP(test.remoteAddr, test.forwardedFor, test.trusted)
			if err != nil {
				t.Fatal(err)
			}
			if got != test.want {
				t.Fatalf("TrustedClientIP() = %q, want %q", got, test.want)
			}
		})
	}
}

func TestTrustedClientIPRejectsUntrustedProxy(t *testing.T) {
	for _, test := range []struct {
		name    string
		trusted []string
	}{
		{name: "different peer", trusted: []string{"192.0.2.0/24"}},
		{name: "empty configuration"},
	} {
		t.Run(test.name, func(t *testing.T) {
			_, err := TrustedClientIP("203.0.113.30:8080", "10.0.0.8", test.trusted)
			if !errors.Is(err, ErrUntrustedProxy) {
				t.Fatalf("TrustedClientIP() error = %v, want ErrUntrustedProxy", err)
			}
		})
	}
}
