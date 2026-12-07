package netx

import (
	"github.com/DevJiyad/Netx/netx/dial"
	"github.com/DevJiyad/Netx/netx/grabbanner"
	"github.com/DevJiyad/Netx/netx/lookup"
	"github.com/DevJiyad/Netx/netx/packetcraft"
	"github.com/DevJiyad/Netx/netx/scan"
	"github.com/DevJiyad/Netx/netx/scanudp"
)

var (
	// Dial
	Tcp        = dial.Tcp
	TcpTimeout = dial.TcpTimeout
	Udp        = dial.Udp
	UdpTimeout = dial.UdpTimeout

	// Scan
	Scan             = scan.Scan
	ScanRange        = scan.ScanRange
	ScanTimeout      = scan.ScanTimeout
	ScanRangeTimeout = scan.ScanRangeTimeout

	// UDP
	ScanUdp        = scanudp.ScanUdp
	ScanUdpRange   = scanudp.ScanUdpRange
	ScanUdpTimeout = scanudp.ScanUdpTimeout

	// Banner
	GrabBanner     = grabbanner.GrabBanner
	GrabBannerConn = grabbanner.GrabBannerConn

	// Lookup
	LookupCName = lookup.LookupCName
	LookupDns   = lookup.LookupDns
	LookupMX    = lookup.LookupMX
	LookupNS    = lookup.LookupNS
	LookupPort  = lookup.LookupPort
	LookupTXT   = lookup.LookupTXT
	RevLookup   = lookup.RevLookup

	// PacketCraft
	PacketCraft = packetcraft.NewBuilder
	SynScan     = packetcraft.SynScan
	FinScan     = packetcraft.FinScan
	XmasScan    = packetcraft.XmasScan
	NullScan    = packetcraft.NullScan
	CraftUdp    = packetcraft.UdpScan
)