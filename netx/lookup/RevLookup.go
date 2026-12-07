package lookup

import (
	"errors"
	"net"
	"strings"
)

// RevLookup performs a reverse DNS lookup and returns the primary hostname for an IP.
func RevLookup(ip string) (string, error) {
	if ip == "" || ip == " " {
		return "", errors.New("IP address is required")
	}
	if net.ParseIP(ip) == nil {
		return "", errors.New("invalid IP address")
	}

	names, err := net.LookupAddr(ip)
	if err != nil {
		return "", err
	}
	if len(names) == 0 {
		return "", errors.New("no hostnames found for IP")
	}

	// Remove trailing dot (e.g., "dns.google." -> "dns.google")
	return strings.TrimSuffix(names[0], "."), nil
}
