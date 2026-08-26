package runtime

import (
	"fmt"
	"net"
)

func ResolveLoopbackAddr(host string, port int) (string, error) {
	if host != "127.0.0.1" {
		return "", fmt.Errorf("only 127.0.0.1 is allowed, got %q", host)
	}
	if port <= 0 || port > 65535 {
		return "", fmt.Errorf("invalid port %d", port)
	}
	return fmt.Sprintf("%s:%d", host, port), nil
}

func ListenTCP(host string, port int) (net.Listener, error) {
	addr, err := ResolveLoopbackAddr(host, port)
	if err != nil {
		return nil, err
	}
	return net.Listen("tcp", addr)
}
