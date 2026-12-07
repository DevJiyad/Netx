package scanudp

import (
	"errors"
	"slices"
	"sync"
	"time"
)

func ScanUdpRange(host string, start, end int, timeout time.Duration) (ports []int, err error) {
	if start < 1 {
		return nil, errors.New("Starting port is less than 1")
	}
	if end > 65535 {
		return nil, errors.New("Ending port is more than 65535")
	}

	var wg sync.WaitGroup
	var mu sync.Mutex
	sem := make(chan struct{}, 50)

	for port := start; port <= end; port++ {
		sem <- struct{}{}

		wg.Go(func() {
			defer func() {
				 <- sem
			}()
			if ScanUdp(host, port, timeout){
				mu.Lock()
				ports = append(ports, port)
				mu.Unlock()
			}
		})
	}
	wg.Wait()
	slices.Sort(ports)
	return ports, nil
}
