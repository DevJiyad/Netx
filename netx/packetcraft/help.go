package packetcraft

func SynScan(target string, port uint16) (bool, error) {
	return NewBuilder().Protocol(TCP).Flags(SYN).To(target, port).Send()
}

func FinScan(target string, port uint16) (bool, error) {
	return NewBuilder().Protocol(TCP).Flags(FIN).To(target, port).Send()
}

func XmasScan(target string, port uint16) (bool, error) {
	return NewBuilder().Protocol(TCP).Flags(XMAS).To(target, port).Send()
}

func NullScan(target string, port uint16) (bool, error) {
	return NewBuilder().Protocol(TCP).Flags(NULL).To(target, port).Send()
}

func UdpScan(target string, port uint16) (bool, error) {
	return NewBuilder().Protocol(UDP).To(target, port).Send()
}

func AckScan(target string, port uint16) (bool, error) {
	return NewBuilder().Protocol(TCP).Flags(ACK).To(target, port).Send()
}

func MaimonScan(target string, port uint16) (bool, error) {
	return NewBuilder().Protocol(TCP).Flags(MAIMON).To(target, port).Send()
}
