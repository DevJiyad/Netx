package grabbanner

import (
	"errors"
	"fmt"
	"net"
	"reflect"
	"strings"
	"time"
)

func GrabBannerConn(conn net.Conn, host string, port int, timeout time.Duration) (string, error) {
	if isNilConn(conn) {
		return "", errors.New("connection cannot be nil")
	}

	trimmedHost := strings.TrimSpace(host)
	if trimmedHost == "" {
		return "", errors.New("host cannot be empty")
	}
	if trimmedHost != host {
		return "", fmt.Errorf("host %q cannot contain leading or trailing whitespace", host)
	}

	if port < 1 || port > 65535 {
		return "", fmt.Errorf("invalid port %d: must be between 1 and 65535", port)
	}

	if timeout <= 0 {
		fmt.Println("Warning: timeout set to 2 seconds")
		timeout = 2 * time.Second
	}

	defer conn.Close()

	if err := conn.SetDeadline(time.Now().Add(timeout)); err != nil {
		return "", fmt.Errorf("failed to set deadline on %s:%d: %w", host, port, err)
	}

	buf := make([]byte, 1024)
	read, err := conn.Read(buf)
	if err != nil {
		return "", fmt.Errorf("failed to read banner from %s:%d: %w", host, port, err)
	}

	return strings.TrimSpace(string(buf[:read])), nil
}

// isNilConn safely checks for both untyped nil interfaces and typed nil pointers.
func isNilConn(conn net.Conn) bool {
	if conn == nil {
		return true
	}
	v := reflect.ValueOf(conn)
	return v.Kind() == reflect.Ptr && v.IsNil()
}
