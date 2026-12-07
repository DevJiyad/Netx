package scanudp

import (
	"errors"
	"github.com/DevJiyad/Netx/netx/dial"
	"net"
	"strconv"
	"strings"
	"time"
)

func ScanUdp(host string, port int, timeout time.Duration) bool {
	if port < 1 || port > 65535 {
		return false
	}
	target := net.JoinHostPort(host, strconv.Itoa(port))

	conn, err := dial.UdpTimeout(target, timeout)
	if err != nil {
		return false
	}
	defer conn.Close()

	_ = conn.SetDeadline(time.Now().Add(timeout))

	if _, err := conn.Write([]byte("\x00")); err != nil {
		return false
	}
	buf := make([]byte, 1024)
	_, err = conn.Read(buf)
	if err != nil {
		// If the host sent back ICMP Port Unreachable ("connection refused"), it's closed
		if strings.Contains(err.Error(), "refused") {
			return false
		}
		// If it timed out without ICMP refusal, it's open or filtered
		var netErr net.Error
		if errors.As(err, &netErr) && netErr.Timeout() {
			return true
		}
		return false
	}
	return true

}