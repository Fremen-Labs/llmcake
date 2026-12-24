package cli

import (
	"fmt"
	"net"
	"strconv"
)

const defaultBind = "127.0.0.1:8787"

// ParseBind accepts 127.0.0.1, ::1, 0.0.0.0, and ::. An empty host is rejected.
// An empty string uses the loopback default.
func ParseBind(s string) (host, port string, err error) {
	if s == "" {
		s = defaultBind
	}
	host, port, err = net.SplitHostPort(s)
	if err != nil {
		return "", "", fmt.Errorf("bind: %w", err)
	}
	if err = canonicalPort(port); err != nil {
		return "", "", err
	}
	switch host {
	case "127.0.0.1", "::1", "0.0.0.0", "::":
		return host, port, nil
	default:
		return "", "", fmt.Errorf("bind: host %q is not allowed", host)
	}
}

// DialAddr is the address health dials. It is ::1 only when the bind host is ::1.
// 0.0.0.0 and :: dial 127.0.0.1. A wildcard is never returned.
func DialAddr(host, port string) (string, error) {
	switch host {
	case "::1":
		return net.JoinHostPort("::1", port), nil
	case "127.0.0.1", "0.0.0.0", "::":
		return net.JoinHostPort("127.0.0.1", port), nil
	default:
		return "", fmt.Errorf("health: host %q is not allowed", host)
	}
}

// canonicalPort accepts only a decimal port in 0..65535, with no extra syntax.
// A suffix such as "80@169.254.169.254" must not survive into a URL.
func canonicalPort(port string) error {
	n, err := strconv.ParseUint(port, 10, 16)
	if err != nil || strconv.FormatUint(n, 10) != port {
		return fmt.Errorf("bind: port is not allowed")
	}
	return nil
}
