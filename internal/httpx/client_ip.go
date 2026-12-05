package httpx

import (
	"errors"
	"fmt"
	"net"
	"strings"
)

var (
	// ErrUntrustedProxy indicates that forwarding information came from a peer
	// that is not covered by the trusted proxy configuration.
	ErrUntrustedProxy = errors.New("forwarded client address from an untrusted proxy")
	// ErrInvalidClientAddress indicates that a client address could not be parsed.
	ErrInvalidClientAddress = errors.New("invalid client address")
)

// ClientIP returns the first forwarded address when present, or the remote
// address host otherwise. The returned address is canonical and trimmed.
func ClientIP(remoteAddr, forwardedFor string) (string, error) {
	if forwardedFor != "" {
		return parseClientAddress(firstForwardedAddress(forwardedFor))
	}
	return remoteAddressIP(remoteAddr)
}

// TrustedClientIP accepts forwarding information only when the immediate peer
// matches a configured proxy IP, CIDR range, or explicit host-and-port socket.
func TrustedClientIP(remoteAddr, forwardedFor string, trustedProxyCIDRs []string) (string, error) {
	remote, err := remoteAddressIP(remoteAddr)
	if err != nil {
		return "", err
	}
	if forwardedFor == "" {
		return remote, nil
	}
	if len(trustedProxyCIDRs) == 0 {
		return "", ErrUntrustedProxy
	}

	remoteIP := net.ParseIP(remote)
	trusted, err := trustedPeer(remoteAddr, remoteIP, trustedProxyCIDRs)
	if err != nil {
		return "", err
	}
	if !trusted {
		return "", ErrUntrustedProxy
	}
	return parseClientAddress(firstForwardedAddress(forwardedFor))
}

func firstForwardedAddress(forwardedFor string) string {
	first, _, _ := strings.Cut(forwardedFor, ",")
	return strings.TrimSpace(first)
}

func remoteAddressIP(remoteAddr string) (string, error) {
	value := strings.TrimSpace(remoteAddr)
	if host, _, err := net.SplitHostPort(value); err == nil {
		value = strings.TrimSpace(host)
	} else if strings.HasPrefix(value, "[") && strings.HasSuffix(value, "]") {
		value = strings.TrimSpace(strings.TrimSuffix(strings.TrimPrefix(value, "["), "]"))
	}
	return parseClientAddress(value)
}

func parseClientAddress(value string) (string, error) {
	ip := net.ParseIP(strings.TrimSpace(value))
	if ip == nil {
		return "", fmt.Errorf("%w: %q", ErrInvalidClientAddress, strings.TrimSpace(value))
	}
	return ip.String(), nil
}

func trustedPeer(remoteAddr string, remote net.IP, trustedProxyCIDRs []string) (bool, error) {
	matched := false
	for _, configured := range trustedProxyCIDRs {
		value := strings.TrimSpace(configured)
		if strings.Contains(value, "/") {
			_, network, err := net.ParseCIDR(value)
			if err != nil {
				return false, fmt.Errorf("invalid trusted proxy CIDR %q: %w", value, err)
			}
			if network.Contains(remote) {
				matched = true
			}
			continue
		}
		ip := net.ParseIP(value)
		if ip != nil {
			if ip.Equal(remote) {
				matched = true
			}
			continue
		}
		host, port, err := net.SplitHostPort(value)
		if err != nil || net.ParseIP(host) == nil {
			return false, fmt.Errorf("invalid trusted proxy address %q", value)
		}
		remoteHost, remotePort, remoteErr := net.SplitHostPort(remoteAddr)
		if remoteErr == nil && port == remotePort && net.ParseIP(host).Equal(net.ParseIP(remoteHost)) {
			matched = true
		}
	}
	return matched, nil
}
