package lookup

import (
	"fmt"
	"net"
	"strings"
)

func LookupMX(domain string) ([]string, error) {
	if domain == "" || domain == " " {
		return nil, fmt.Errorf("domain is required")
	}

	records, err := net.LookupMX(domain)
	if err != nil {
		return nil, fmt.Errorf("MX lookup failed for %q: %w", domain, err)
	}
	if len(records) == 0 {
		return nil, fmt.Errorf("no MX records found for domain %q", domain)
	}

	var hosts []string
	for _, mx := range records {
		hosts = append(hosts, strings.TrimSuffix(mx.Host, "."))
	}
	return hosts, nil
}
