package dial

import (
	"net"
	"time"
)

func UdpTimeout(target string, timeout time.Duration) (net.Conn, error) {
	if err := validateTarget(target); err != nil {
		return nil, err
	}
	return net.DialTimeout("udp", target, timeout)
}
