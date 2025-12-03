package main

import (
	"sync"
)

type runner struct {
	producer urlsProvider
	consumer refresher
	config   *config
}

// run runs the runner with provided args.
func (r *runner) run(args []string) error {
	path := args[0]

	var wg sync.WaitGroup
	ch := make(chan string, r.config.maxRequests)
	wg.Go(func() { r.producer.run(path, ch) })
	wg.Go(func() { r.consumer.run(ch) })
	wg.Wait()

	return nil
}

// newRunner creates a new runner instance.
func newRunner(
	producer urlsProvider,
	consumer refresher,
	config *config,
) *runner {
	return &runner{
		producer: producer,
		consumer: consumer,
		config:   config,
	}
}
