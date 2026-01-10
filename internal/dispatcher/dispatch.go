package dispatcher

import (
	"context"
	"sync"

	"github.com/sujalshah-bit/share/internal/api"
	"github.com/sujalshah-bit/share/internal/config"
)

type Dispatcher struct {
	queue   <-chan config.PeerAddr
	workers int
	fetcher api.Fetcher
}

func NewDispatcher(queue <-chan config.PeerAddr, workers int, fetcher api.Fetcher) *Dispatcher {
	return &Dispatcher{
		queue:   queue,
		workers: workers,
		fetcher: fetcher,
	}
}

func (d *Dispatcher) Run(ctx context.Context) error {
	var wg sync.WaitGroup

	for i := 0; i < d.workers; i++ {
		wg.Add(1)
		go func(id int) {
			defer wg.Done()
			d.worker(ctx, id)
		}(i)
	}

	<-ctx.Done()
	wg.Wait()
	return nil
}

func (d *Dispatcher) worker(ctx context.Context, id int) {

	for {
		select {
		case <-ctx.Done():
			return
		case value, ok := <-d.queue:
			if !ok {
				return
			}
			d.fetcher.Fetch(ctx, value)
		}
	}
}
