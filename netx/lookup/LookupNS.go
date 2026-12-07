package lookup

import (
	"fmt"
	"net"
	"strings"
)

func LookupNS(domain string) ([]string, error) {
	if domain == "" || domain == " " {
		return nil, fmt.Errorf("domain is required")
	}

	records, err := net.LookupNS(domain)
	if err != nil {
		return nil, fmt.Errorf("NS lookup failed for %q: %w", domain, err)
	}
	if len(records) == 0 {
		return nil, fmt.Errorf("no NS records found for domain %q", domain)
	}

	var servers []string
	for _, ns := range records {
		servers = append(servers, strings.TrimSuffix(ns.Host, "."))
	}
	return servers, nil
}
