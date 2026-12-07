package dial

import (
	"fmt"
	"net"
	"strconv"
	"time"
)

func validateTarget(target string) error {
	host, portStr, err := net.SplitHostPort(target)
	if err != nil {
		return fmt.Errorf("expected target:port format: %w", err)
	}
	if host == "" {
		return fmt.Errorf("missing host in %q", target)
	}
	port, err := strconv.Atoi(portStr)
	if err != nil || port < 1 || port > 65535 {
		return fmt.Errorf("invalid port %q", portStr)
	}
	return nil
}

func Tcp(target string) (net.Conn, error) {
	return TcpTimeout(target, 3*time.Second)
}
