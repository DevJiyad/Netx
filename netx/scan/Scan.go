package scan

import (
	"fmt"
	"strconv"
	"github.com/DevJiyad/Netx/netx/dial"
	"net"
)

func Scan(host string, port int) bool {
	if port < 1 || port > 65535 {
		fmt.Printf("invalid port %d (must be between 1 and 65535)\n", port)
		return false
	}
	target := net.JoinHostPort(host, strconv.Itoa(port))
	conn, err := dial.Tcp(target)
	if err != nil {
		return false
	}
	defer conn.Close()
	return true
}
