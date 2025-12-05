package main

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
)

func _getServer(status int, rf *requestRefresher, t *testing.T) *httptest.Server {
	return httptest.NewServer(http.HandlerFunc(
		func(w http.ResponseWriter, r *http.Request) {
			w.WriteHeader(status)
			assert.Equal(t, rf.userAgent, r.Header.Get("User-Agent"))
		}),
	)
}

func TestNewRequestRefresher(t *testing.T) {
	config := newConfig()
	logger := NewMockLoggerInterface(t)

	r := newRequestRefresher(config, logger)
	assert.NotNil(t, r)
	assert.Equal(t, config, r.config)
	assert.Equal(t, logger, r.logger)
	assert.NotEmpty(t, r.userAgent)
}

func TestRequestRefresher_Run(t *testing.T) {
	config := newConfig()
	config.rateLimit = 300 * time.Millisecond
	logger := NewMockLoggerInterface(t)
	urlsCount := 3
	ch := make(chan string, urlsCount)
	r := newRequestRefresher(config, logger)
	server := _getServer(http.StatusOK, r, t)

	for i := range urlsCount {
		url := fmt.Sprintf("%s/%d", server.URL, i)
		logger.EXPECT().Info(
			mock.AnythingOfType("string"), []any{url},
		).Return().Once()
		ch <- url
	}
	close(ch)
	start := time.Now()
	r.Run(ch)
	end := time.Since(start)
	assert.GreaterOrEqual(t, end, time.Duration(urlsCount)*config.rateLimit)
}

func TestRequestRefresher_Run_ErrorLogging(t *testing.T) {
	config := newConfig()
	config.rateLimit = 1 * time.Microsecond
	logger := NewMockLoggerInterface(t)
	ch := make(chan string, 3)
	r := newRequestRefresher(config, logger)
	server := _getServer(http.StatusNotFound, r, t)
	defer server.Close()

	logger.EXPECT().Info(
		mock.AnythingOfType("string"), []any{server.URL},
	).Return().Once()
	logger.EXPECT().Error(
		mock.AnythingOfType("string"), []any{server.URL, http.StatusNotFound},
	).Return().Once()
	ch <- server.URL

	close(ch)
	r.Run(ch)
}

func TestRequestRefresher_Run_ServerError(t *testing.T) {
	config := newConfig()
	config.rateLimit = 1 * time.Microsecond
	config.panicOnServerError = true
	logger := NewMockLoggerInterface(t)
	r := newRequestRefresher(config, logger)
	server := _getServer(http.StatusServiceUnavailable, r, t)
	defer server.Close()

	logger.EXPECT().Error(
		mock.AnythingOfType("string"), []any{server.URL, http.StatusServiceUnavailable},
	).Return().Once()

	assert.Panics(t, func() { r._refresh(server.URL) }) // remove check of private method
}
