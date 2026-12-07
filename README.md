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

## Quick Start

```bash
go get GITHUB_DOMAIN/DevJiyad/Netx
```

```go
package main

import (
	"fmt"
	"GITHUB_DOMAIN/DevJiyad/Netx/netx"
)

func main() {
	ip, _ := netx.LookupDns("scanme.nmap.org")
	open, _ := netx.SynScan(ip, 80)
	fmt.Println("Port 80 Open:", open)
}
```
