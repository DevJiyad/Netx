package dial

import (
	"net"
	"strconv"
	"time"
)

func Udp(host string, port int) (net.Conn, error) {
	target := net.JoinHostPort(host, strconv.Itoa(port))
	conn, err := net.DialTimeout("udp", target, 3*time.Second)
	if err != nil {
		return nil, err
	}
	return conn, nil
}
