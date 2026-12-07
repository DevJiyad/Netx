package lookup

import (
	"errors"
	"net"
)

func LookupTXT(domain string) ([]string, error) {
	if domain == "" || domain == " " {
		return nil, errors.New("domain cannot be empty")
	}

	records, err := net.LookupTXT(domain)
	if err != nil {
		return nil, err
	}
	if len(records) == 0 {
		return nil, errors.New("no TXT records found")
	}

	return records, nil
}
