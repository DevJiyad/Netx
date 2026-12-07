# Netx

A fast, modular networking and raw packet-crafting library for Go.

## The Problem
Building raw packet tools in Go normally forces you to write 90+ lines of ugly boilerplate—finding network interfaces, sending ARP requests for your router's MAC address, computing checksums, and managing socket timeouts—just to send a single `SYN` packet.

## The Solution
`Netx` hides all the low-level setup behind **1-line Nmap-style functions** (`netx.SynScan`, `netx.XmasScan`) and a **fluent packet builder** (`netx.PacketCraft()`), alongside fast TCP/UDP dialing, banner grabbing, and DNS lookups.

## Why Beginners Love It
* **Zero Boilerplate:** Run a half-open `SYN` scan or DNS lookup in 1 line instead of 100.
* **Readable Code:** Chain methods like `.Protocol().Flags().To().Send()`—it reads like plain English.
* **Full Control When Ready:** Drop down to raw bytes with `.Bytes()` or custom TCP flags whenever you want to learn how packets actually work.

### Pros
* **1-Line Simplicity:** Turns complex `gopacket` layer serialization and ARP gateway lookups into single function calls.
* **All-in-One Toolkit:** Combines standard `net` utilities (DNS, banners, TCP/UDP connect scans) with raw packet injection in one import.
* **Full TCP Flag Control:** Supports all 9 official TCP flags (`SYN`, `FIN`, `XMAS`, `NULL`, `ACK`, `MAIMON`, `ECE`, `CWR`, `NS`) plus custom payloads.

### Cons
* **Hides Core Networking Concepts:** Abstracting everything into 1 line hides ARP resolution, Ethernet/IP/TCP headers, and checksum math that every network engineer should eventually learn under the hood.
* **Admin / Root Required:** Raw packet injection (`packetcraft`) requires Administrator rights on Windows (or `sudo` on Linux/macOS).
* **Requires Npcap / libpcap:** Because `packetcraft` wraps `gopacket/pcap`, Windows users must have [Npcap](https://npcap.com) installed and CGO enabled.
* **IPv4 Only (Currently):** Raw packet crafting currently targets IPv4 networks and standard `.1` gateway setups.
* **Windows Only (Currently):** Linux and macOS raw packet injection is not yet tested or supported.


## Quick Start

```bash
go get github.com/DevJiyad/Netx
```

```go
package main

import (
	"fmt"
	"github.com/DevJiyad/Netx/netx"
)

func main() {
	ip, _ := netx.LookupDns("scanme.nmap.org")
	open, _ := netx.SynScan(ip, 80)
	fmt.Println("Port 80 Open:", open)
}
```
