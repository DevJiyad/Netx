package scan

import (
	"errors"
	"slices"
	"sync"
)

func ScanRange(host string, start int, end int) (ports []int, err error) {
	if start < 1 {
		return nil, errors.New("starting port is less than 1")
	}
	if end > 65535 {
		return nil, errors.New("ending port is more than 65535")
	}
	if start > end {
		return nil, errors.New("starting port cannot be greater than ending port")
	}

	var wg sync.WaitGroup
	var mu sync.Mutex

	sem := make(chan struct{}, 500)
	for port := start; port <= end; port++ {
		sem <- struct{}{}
		wg.Go(func() {
			defer func() { <-sem }()
			if Scan(host, port) {
				mu.Lock()
				ports = append(ports, port)
				mu.Unlock()
			}
		})
	}

	wg.Wait()
	slices.Sort(ports) // Keeps the returned ports in ascending order
	return ports, nil
}
