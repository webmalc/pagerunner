package main

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
)

// TestNewRunner tests the constructor creates a runner with correct dependencies.
func TestNewRunner(t *testing.T) {
	producer := NewMockUrlsProvider(t)
	consumer := NewMockRefresher(t)
	cfg := &config{}

	r := newRunner(producer, consumer, cfg)

	assert.NotNil(t, r)
	assert.Equal(t, producer, r.producer)
	assert.Equal(t, consumer, r.consumer)
	assert.Equal(t, cfg, r.config)
}

// TestRunner_Run tests that Run coordinates producer and consumer correctly.
func TestRunner_Run(t *testing.T) {
	producer := NewMockUrlsProvider(t)
	consumer := NewMockRefresher(t)
	cfg := &config{}
	path := "/test/path"

	// Expect producer to be called with path and channel
	producer.EXPECT().Run(path, mock.AnythingOfType("chan<- string")).Return().Once()

	// Expect consumer to receive the channel
	consumer.EXPECT().Run(mock.AnythingOfType("<-chan string")).Return().Once()

	r := newRunner(producer, consumer, cfg)
	err := r.Run([]string{path})

	assert.NoError(t, err)
}
