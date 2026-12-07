package lookup

import (
	"errors"
	"fmt"
	"net"
)

// changes from domain to its ip address
func LookupDns(domain string) (string, error) {
	if domain == "" || domain == " " {
		return "", errors.New("domain is required")
	}

	ips, err := net.LookupHost(domain)
	if err != nil {
		return "", fmt.Errorf("host lookup failed for %q: %w", domain, err)
	}
	if len(ips) == 0 {
		return "", fmt.Errorf("no IP addresses found for host %q", domain)
	}

	return ips[0], nil
}
