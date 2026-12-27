package worker

import (
	"fmt"
	"time"
)

type Worker struct {
	interval time.Duration
	statsFn  func() (int64, int)
	stopCh   chan struct{}
	doneCh   chan struct{}
}

func NewWorker(interval time.Duration, statsFn func() (int64, int)) *Worker {
	return &Worker{
		interval: interval,
		statsFn:  statsFn,
		stopCh:   make(chan struct{}),
		doneCh:   make(chan struct{}),
	}
}

func (w *Worker) Start() {
	go func() {
		defer close(w.doneCh)
		ticker := time.NewTicker(w.interval)
		defer ticker.Stop()

		for {
			select {
			case <-ticker.C:
				reqs, keys := w.statsFn()
				fmt.Printf("[worker] requests: %d, keys: %d\n", reqs, keys)
			case <-w.stopCh:
				fmt.Println("[worker] stopping background worker")
				return
			}
		}
	}()
}

func (w *Worker) Stop() {
	close(w.stopCh)
	<-w.doneCh
}
