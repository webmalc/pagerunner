package main

import (
	"sync"
)

type runner struct {
	producer UrlsProvider
	consumer Refresher
	config   *config
}

// run runs the runner with provided args.
func (r *runner) Run(args []string) error {
	path := args[0]

	var wg sync.WaitGroup
	ch := make(chan string, r.config.maxRequests)
	wg.Go(func() { r.producer.Run(path, ch) })
	wg.Go(func() { r.consumer.Run(ch) })
	wg.Wait()

	return nil
}

// newRunner creates a new runner instance.
func newRunner(
	producer UrlsProvider,
	consumer Refresher,
	config *config,
) *runner {
	return &runner{
		producer: producer,
		consumer: consumer,
		config:   config,
	}
}
