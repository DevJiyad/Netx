# Netx

A fast, modular networking and raw packet-crafting framework for Go. 

`Netx` eliminates the 90+ lines of boilerplate normally required for raw packet injection, ARP gateway resolution, and socket timeouts—giving you **1-line Nmap-style scans** and a **fluent packet builder** with full control over every TCP/UDP header bit.

## Features

* **1-Line Raw Scans (`packetcraft`):** Half-open `SYN`, `FIN`, `Xmas`, `Null`, `ACK`, `Maimon`, and raw `UDP` scans out of the box.
* **Fluent Packet Builder:** Chain `.Protocol()`, `.Flags()`, `.Payload()`, `.Timeout()`, `.Bytes()`, and `.Send()` to craft and inject custom frames.
* **Standard Network Suite:** Fast TCP/UDP dialing, concurrent port-range scanning, service banner grabbing, and full DNS record lookups (`A`, `CNAME`, `MX`, `NS`, `TXT`, `PTR`).

## Installation

```bash
go get github.com/DevJiyad/Netx
```

> **Windows Note:** Raw packet features (`packetcraft`) require [Npcap](https://npcap.com) installed in *WinPcap API-compatible Mode* and running your terminal as **Administrator**.

## Quick Start: Raw SYN Scan

```go
package main

import (
	"fmt"
	"github.com/DevJiyad/Netx/netx"
	"github.com/DevJiyad/Netx/netx/packetcraft"
)

func main() {
	// 1. Resolve domain to IPv4
	ip, err := netx.LookupDns("scanme.nmap.org")
	if err != nil {
		panic(err)
	}

	// 2. Fast 1-line half-open SYN scan
	open, err := netx.SynScan(ip, 80)
	if err != nil {
		fmt.Println("Scan error:", err)
		return
	}
	fmt.Printf("Port 80 Open: %v\n", open)

	// 3. Full custom packet crafting with Fluent Builder
	xmasOpen, _ := netx.PacketCraft().
		Protocol(packetcraft.TCP).
		Flags(packetcraft.XMAS).
		To(ip, 443).
		Send()
	fmt.Printf("Port 443 Xmas Scan: %v\n", xmasOpen)
}
```

## Available Raw Scan Presets

| Nmap Equivalent | Scan Type | `Netx` Function |
| :--- | :--- | :--- |
| `-sS` | TCP SYN (Half-Open) | `netx.SynScan(ip, port)` |
| `-sF` | TCP FIN Stealth | `netx.FinScan(ip, port)` |
| `-sX` | TCP Xmas Tree | `netx.XmasScan(ip, port)` |
| `-sN` | TCP Null | `netx.NullScan(ip, port)` |
| `-sA` | TCP ACK (Firewall Map) | `netx.AckScan(ip, port)` |
| `-sM` | TCP Maimon | `netx.MaimonScan(ip, port)` |
| `-sU` | Raw UDP | `netx.CraftUdp(ip, port)` |
