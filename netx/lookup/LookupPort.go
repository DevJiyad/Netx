package lookup

import (
	"errors"
	"net"
)

// LookupPort resolves a service name (like "http" or "ssh") to its standard TCP port number.
func LookupPort(service string) (int, error) {
	if service == "" || service == " " {
		return 0, errors.New("service name is required")
	}

	port, err := net.LookupPort("tcp", service)
	if err != nil {
		return 0, err
	}

	return port, nil
}
