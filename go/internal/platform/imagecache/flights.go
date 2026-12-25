package imagecache

import (
	"context"
	"sync"
)

// flight 表示同 key 的一次进行中回源。
type flight struct {
	done chan struct{}
	err  error
}

// Flights 合并同 key 的并发回源，避免缓存未命中时重复拉取。
type Flights struct {
	mu      sync.Mutex
	flights map[string]*flight
}

func NewFlights() *Flights {
	return &Flights{flights: make(map[string]*flight)}
}

func (flights *Flights) run(ctx context.Context, key string, fetch func(context.Context) error) error {
	flights.mu.Lock()
	if existing, ok := flights.flights[key]; ok {
		flights.mu.Unlock()
		select {
		case <-existing.done:
			return existing.err
		case <-ctx.Done():
			return ctx.Err()
		}
	}
	current := &flight{done: make(chan struct{})}
	flights.flights[key] = current
	flights.mu.Unlock()

	err := fetch(ctx)

	flights.mu.Lock()
	current.err = err
	delete(flights.flights, key)
	close(current.done)
	flights.mu.Unlock()
	return err
}

// OpenCached 先查缓存，未命中时合并回源并回读；命中不回源。
func OpenCached(ctx context.Context, store Store, flights *Flights, key string, fetch func(context.Context) error) (Image, error) {
	if store == nil {
		return Image{}, ErrUnavailable
	}
	image, ok, err := store.Get(ctx, key)
	if err != nil {
		return Image{}, err
	}
	if ok {
		return image, nil
	}
	if flights == nil {
		flights = NewFlights()
	}
	if err = flights.run(ctx, key, fetch); err != nil {
		return Image{}, err
	}
	image, ok, err = store.Get(ctx, key)
	if err != nil {
		return Image{}, err
	}
	if !ok {
		return Image{}, ErrUnavailable
	}
	image.CacheHit = false
	return image, nil
}
