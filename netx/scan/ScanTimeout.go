package scan

import (
	"fmt"
	"github.com/DevJiyad/Netx/netx/dial"
	"net"
	"strconv"
	"time"
)

func ScanTimeout(host string, port int, timeout time.Duration) bool {
	if host == "" || host == " " {
		fmt.Println("Host is required")
		return false
	}
	if port < 1 || port > 65535 {
		fmt.Printf("invalid port %d (must be between 1 and 65535)\n", port)
		return false
	}
	target := net.JoinHostPort(host, strconv.Itoa(port))
	conn, err := dial.TcpTimeout(target, timeout)
	if err != nil {
		return false
	}
	defer conn.Close()
	return true
}
