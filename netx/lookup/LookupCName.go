package lookup

import (
	"errors"
	"fmt"
	"net"
	"strings"
)

func LookupCName(domain string) (string, error) {
	if domain == "" || domain == " " {
		return "", errors.New("domain is required")
	}

	cname, err := net.LookupCNAME(domain)
	if err != nil {
		return "", fmt.Errorf("CNAME lookup failed for %q: %w", domain, err)
	}

	return strings.TrimSuffix(cname, "."), nil
}
