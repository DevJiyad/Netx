package scanudp

import (
	"github.com/DevJiyad/Netx/netx/dial"
	"net"
	"strconv"
	"time"
)

func ScanUdpTimeout(host string, port int, timeout time.Duration) bool {
	target := net.JoinHostPort(host, strconv.Itoa(port))
	conn, err := dial.UdpTimeout(target, timeout)
	if err != nil {
		return false
	}
	defer conn.Close()

	// Set max wait time for sending + receiving a response
	if err := conn.SetDeadline(time.Now().Add(timeout)); err != nil {
		return false
	}

	// Send a 1-byte probe to trigger a response or ICMP Port Unreachable
	if _, err := conn.Write([]byte{0x00}); err != nil {
		return false
	}

	buf := make([]byte, 1024)
	_, err = conn.Read(buf)
	if err != nil {
		// If it timed out without an ICMP rejection, UDP ports are treated as open|filtered
		if netErr, ok := err.(net.Error); ok && netErr.Timeout() {
			return true
		}
		// Connection refused (ICMP Port Unreachable) = definitely closed
		return false
	}

	// Got an actual UDP reply back = definitely open
	return true
}
