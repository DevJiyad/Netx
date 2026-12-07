package grabbanner

import (
	"errors"
	"fmt"
	"github.com/DevJiyad/Netx/netx/dial"
	"net"
	"strconv"
	"strings"
	"time"
)

func GrabBanner(host string, port int, timeout time.Duration) (string, error) {
	if strings.TrimSpace(host) == "" {
		return "", errors.New("host cannot be empty")
	}

	if port < 1 || port > 65535 {
		return "", errors.New("port must be between 1 and 65535")
	}
	if timeout <= 0 {
		fmt.Println("Warning: timeout setted to 2 seconds")
		timeout = 2 * time.Second // Fallback to a safe default if 0 or negative is passed
	}

	target := net.JoinHostPort(host, strconv.Itoa(port))
	conn, err := dial.TcpTimeout(target, timeout)
	if err != nil {
		return "", fmt.Errorf("failed to connect to %s: %w", target, err)
	}

	return GrabBannerConn(conn, host, port, timeout)
}
