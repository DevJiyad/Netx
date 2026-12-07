package packetcraft

import (
	"fmt"
	"math/rand/v2"
	"net"
	"time"

	"github.com/gopacket/gopacket"
	"github.com/gopacket/gopacket/layers"
	"github.com/gopacket/gopacket/pcap"
)

type ProtoType string

const (
	TCP ProtoType = "tcp"
	UDP ProtoType = "udp"
)

// TCPFlags represents all 9 official TCP header flag bits.
type TCPFlags struct {
	SYN bool
	ACK bool
	FIN bool
	RST bool
	PSH bool
	URG bool
	ECE bool
	CWR bool
	NS  bool
}

// Built-in Nmap-style scan presets
var (
	SYN    = TCPFlags{SYN: true}
	FIN    = TCPFlags{FIN: true}
	XMAS   = TCPFlags{FIN: true, PSH: true, URG: true}
	NULL   = TCPFlags{}
	ACK    = TCPFlags{ACK: true}
	MAIMON = TCPFlags{FIN: true, ACK: true}
	SYNACK = TCPFlags{SYN: true, ACK: true}
	ALL    = TCPFlags{SYN: true, ACK: true, FIN: true, RST: true, PSH: true, URG: true, ECE: true, CWR: true, NS: true}
)

type NetDevice struct {
	Name      string
	SrcIP     net.IP
	MAC       net.HardwareAddr
	GatewayIP net.IP
}

func GetActiveDevice() (*NetDevice, error) {
	devices, err := pcap.FindAllDevs()
	if err != nil {
		return nil, err
	}

	ifaces, _ := net.Interfaces()
	for _, dev := range devices {
		for _, addr := range dev.Addresses {
			ip4 := addr.IP.To4()
			if ip4 != nil && !ip4.IsLoopback() {
				for _, iface := range ifaces {
					addrs, _ := iface.Addrs()
					for _, a := range addrs {
						if ipNet, ok := a.(*net.IPNet); ok && ipNet.IP.Equal(ip4) {
							return &NetDevice{
								Name:      dev.Name,
								SrcIP:     ip4,
								MAC:       iface.HardwareAddr,
								GatewayIP: detectGateway(ip4),
							}, nil
						}
					}
				}
			}
		}
	}
	return nil, fmt.Errorf("no active IPv4 network interface found")
}

// detectGateway returns your router's IPv4 address (e.g., 192.168.1.10 -> 192.168.1.1).
func detectGateway(localIP net.IP) net.IP {
	gw := make(net.IP, 4)
	copy(gw, localIP.To4())
	gw[3] = 1
	return gw
}

// PacketBuilder gives fluent full control over packet crafting and sending.
type PacketBuilder struct {
	proto   ProtoType
	flags   TCPFlags
	target  string
	port    uint16
	srcPort uint16
	timeout time.Duration
	payload []byte
}

func NewBuilder() *PacketBuilder {
	return &PacketBuilder{
		proto:   TCP,
		flags:   SYN,
		srcPort: uint16(40000 + rand.IntN(20000)),
		timeout: 2 * time.Second,
	}
}

func (b *PacketBuilder) Protocol(p ProtoType) *PacketBuilder {
	b.proto = p
	return b
}

func (b *PacketBuilder) Flags(f TCPFlags) *PacketBuilder {
	b.flags = f
	return b
}

func (b *PacketBuilder) To(target string, port uint16) *PacketBuilder {
	b.target = target
	b.port = port
	return b
}

func (b *PacketBuilder) SrcPort(port uint16) *PacketBuilder {
	b.srcPort = port
	return b
}

func (b *PacketBuilder) Timeout(d time.Duration) *PacketBuilder {
	b.timeout = d
	return b
}

func (b *PacketBuilder) Payload(data []byte) *PacketBuilder {
	b.payload = data
	return b
}

// serialize crafts the Ethernet + IPv4 + TCP/UDP + Payload bytes.
func (b *PacketBuilder) serialize(dev *NetDevice, dstMAC net.HardwareAddr, dstIP net.IP) ([]byte, error) {
	eth := layers.Ethernet{
		SrcMAC:       dev.MAC,
		DstMAC:       dstMAC,
		EthernetType: layers.EthernetTypeIPv4,
	}

	ip := layers.IPv4{
		Version: 4,
		IHL:     5,
		TTL:     64,
		SrcIP:   dev.SrcIP,
		DstIP:   dstIP,
	}

	buf := gopacket.NewSerializeBuffer()
	opts := gopacket.SerializeOptions{FixLengths: true, ComputeChecksums: true}

	if b.proto == UDP {
		ip.Protocol = layers.IPProtocolUDP
		udp := layers.UDP{
			SrcPort: layers.UDPPort(b.srcPort),
			DstPort: layers.UDPPort(b.port),
		}
		if err := udp.SetNetworkLayerForChecksum(&ip); err != nil {
			return nil, err
		}
		err := gopacket.SerializeLayers(buf, opts, &eth, &ip, &udp, gopacket.Payload(b.payload))
		return buf.Bytes(), err
	}

	ip.Protocol = layers.IPProtocolTCP
	tcp := layers.TCP{
		SrcPort: layers.TCPPort(b.srcPort),
		DstPort: layers.TCPPort(b.port),
		Seq:     rand.Uint32(),
		SYN:     b.flags.SYN,
		ACK:     b.flags.ACK,
		FIN:     b.flags.FIN,
		RST:     b.flags.RST,
		PSH:     b.flags.PSH,
		URG:     b.flags.URG,
		ECE:     b.flags.ECE,
		CWR:     b.flags.CWR,
		NS:      b.flags.NS,
		Window:  14600,
	}
	if err := tcp.SetNetworkLayerForChecksum(&ip); err != nil {
		return nil, err
	}
	err := gopacket.SerializeLayers(buf, opts, &eth, &ip, &tcp, gopacket.Payload(b.payload))
	return buf.Bytes(), err
}

// Bytes builds and returns the raw packet bytes without sending them.
func (b *PacketBuilder) Bytes() ([]byte, error) {
	dstIP := net.ParseIP(b.target).To4()
	if dstIP == nil {
		return nil, fmt.Errorf("invalid IPv4 target: %s", b.target)
	}
	dev, err := GetActiveDevice()
	if err != nil {
		return nil, err
	}
	handle, err := pcap.OpenLive(dev.Name, 65536, true, 200*time.Millisecond)
	if err != nil {
		return nil, err
	}
	defer handle.Close()

	routerMAC, err := getRouterMAC(handle, dev)
	if err != nil {
		return nil, err
	}
	return b.serialize(dev, routerMAC, dstIP)
}

// Send builds the packet, transmits it on the wire, and interprets the response.
func (b *PacketBuilder) Send() (bool, error) {
	dstIP := net.ParseIP(b.target).To4()
	if dstIP == nil {
		return false, fmt.Errorf("invalid IPv4 target: %s", b.target)
	}
	dev, err := GetActiveDevice()
	if err != nil {
		return false, err
	}
	handle, err := pcap.OpenLive(dev.Name, 65536, true, 200*time.Millisecond)
	if err != nil {
		return false, err
	}
	defer handle.Close()

	routerMAC, err := getRouterMAC(handle, dev)
	if err != nil {
		return false, err
	}

	filter := fmt.Sprintf("%s and src host %s and dst port %d", b.proto, dstIP.String(), b.srcPort)
	if err := handle.SetBPFFilter(filter); err != nil {
		return false, err
	}

	pktBytes, err := b.serialize(dev, routerMAC, dstIP)
	if err != nil {
		return false, err
	}
	if err := handle.WritePacketData(pktBytes); err != nil {
		return false, err
	}

	src := gopacket.NewPacketSource(handle, handle.LinkType())
	deadline := time.Now().Add(b.timeout)
	for time.Now().Before(deadline) {
		pkt, err := src.NextPacket()
		if err != nil {
			continue
		}
		if b.proto == UDP {
			return true, nil
		}
		if tcpLayer := pkt.Layer(layers.LayerTypeTCP); tcpLayer != nil {
			tcp := tcpLayer.(*layers.TCP)
			if b.flags.SYN {
				if tcp.SYN && tcp.ACK {
					return true, nil // Open
				}
				if tcp.RST {
					return false, nil // Closed
				}
			} else if b.flags.ACK && !b.flags.FIN {
				// ACK firewall scan: RST means port is unfiltered (reachable)
				if tcp.RST {
					return true, nil
				}
			} else {
				// Stealth scans (FIN, XMAS, NULL, MAIMON): RST means closed
				if tcp.RST {
					return false, nil
				}
			}
		}
	}

	// Timeout / silence: open|filtered for stealth scans, false for SYN/ACK/UDP
	isStealth := b.proto == TCP && !b.flags.SYN && !(b.flags.ACK && !b.flags.FIN)
	return isStealth, nil
}

func getRouterMAC(handle *pcap.Handle, dev *NetDevice) (net.HardwareAddr, error) {
	eth := layers.Ethernet{
		SrcMAC:       dev.MAC,
		DstMAC:       net.HardwareAddr{0xff, 0xff, 0xff, 0xff, 0xff, 0xff},
		EthernetType: layers.EthernetTypeARP,
	}
	arp := layers.ARP{
		AddrType:          layers.LinkTypeEthernet,
		Protocol:          layers.EthernetTypeIPv4,
		HwAddressSize:     6,
		ProtAddressSize:   4,
		Operation:         layers.ARPRequest,
		SourceHwAddress:   []byte(dev.MAC),
		SourceProtAddress: []byte(dev.SrcIP.To4()),
		DstHwAddress:      []byte{0, 0, 0, 0, 0, 0},
		DstProtAddress:    []byte(dev.GatewayIP.To4()),
	}

	buf := gopacket.NewSerializeBuffer()
	opts := gopacket.SerializeOptions{FixLengths: true, ComputeChecksums: true}
	if err := gopacket.SerializeLayers(buf, opts, &eth, &arp); err != nil {
		return nil, err
	}
	if err := handle.WritePacketData(buf.Bytes()); err != nil {
		return nil, err
	}

	src := gopacket.NewPacketSource(handle, handle.LinkType())
	deadline := time.Now().Add(2 * time.Second)
	for time.Now().Before(deadline) {
		pkt, err := src.NextPacket()
		if err != nil {
			continue
		}
		if arpLayer := pkt.Layer(layers.LayerTypeARP); arpLayer != nil {
			reply := arpLayer.(*layers.ARP)
			if reply.Operation == layers.ARPReply && net.IP(reply.SourceProtAddress).Equal(dev.GatewayIP) {
				return net.HardwareAddr(reply.SourceHwAddress), nil
			}
		}
	}
	return nil, fmt.Errorf("ARP timeout: could not find router MAC")
}
