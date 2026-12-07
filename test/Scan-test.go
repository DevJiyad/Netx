package main

import (
	"fmt"
	"github.com/DevJiyad/Netx/netx"
	"github.com/DevJiyad/Netx/netx/packetcraft"
)

// packet craft only accepts
// ipv4 not domains so you need to use our LookupDns
// feature for it

func main() {
	target := "scanme.nmap.org"
	resIP, err := netx.LookupDns(target)
	if err != nil {
		fmt.Println("DNS error:", err)
		return
	}

	syn, err := netx.PacketCraft().
		Protocol(packetcraft.TCP).
		Flags(packetcraft.SYN).
		To(resIP, 80).
		Send()

	if err != nil {
		fmt.Println(err)
	}
	fmt.Println("Port 80 Open:", syn, "| Error:", err)
}
