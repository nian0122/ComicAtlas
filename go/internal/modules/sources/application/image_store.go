package application

import (
	"context"
	"sync"

	"comicatlas.local/backend/internal/modules/sources/application/ports"
)

// imageFlight 表示同 key 的一次进行中回源。
type imageFlight struct {
	done chan struct{}
	err  error
}

// imageFlights 合并同 key 的并发回源，避免缓存未命中时重复拉取。
type imageFlights struct {
	mu      sync.Mutex
	flights map[string]*imageFlight
}

func newImageFlights() *imageFlights {
	return &imageFlights{flights: make(map[string]*imageFlight)}
}

func (flights *imageFlights) run(ctx context.Context, key string, fetch func(context.Context) error) error {
	flights.mu.Lock()
	if flight, ok := flights.flights[key]; ok {
		flights.mu.Unlock()
		select {
		case <-flight.done:
			return flight.err
		case <-ctx.Done():
			return ctx.Err()
		}
	}
	flight := &imageFlight{done: make(chan struct{})}
	flights.flights[key] = flight
	flights.mu.Unlock()

	err := fetch(ctx)

	flights.mu.Lock()
	flight.err = err
	delete(flights.flights, key)
	close(flight.done)
	flights.mu.Unlock()
	return err
}

// openCached 先查磁盘缓存，未命中时合并回源并回读；命中不回源。
func openCached(ctx context.Context, cache ports.PageCache, flights *imageFlights, key string, fetch func(context.Context) error) (ports.PageImage, error) {
	if cache == nil {
		return ports.PageImage{}, ErrUpstream
	}
	image, ok, err := cache.Get(ctx, key)
	if err != nil {
		return ports.PageImage{}, err
	}
	if ok {
		return image, nil
	}
	if err = flights.run(ctx, key, fetch); err != nil {
		return ports.PageImage{}, err
	}
	image, ok, err = cache.Get(ctx, key)
	if err != nil {
		return ports.PageImage{}, err
	}
	if !ok {
		return ports.PageImage{}, ErrUpstream
	}
	image.CacheHit = false
	return image, nil
}
