package main

import (
	"fmt"
	"net/http"
	"sync"
	"time"
)

type requestRefresher struct {
	logger    loggerInterface
	userAgent string
	client    *http.Client
	config    *config
}

// run runs the request refresher.
func (r *requestRefresher) run(ch <-chan string) {
	var wg sync.WaitGroup
	limiter := time.Tick(r.config.rateLimit)
	for url := range ch {
		<-limiter
		r.logger.info("Got URL to refresh", url)
		wg.Go(func() { r._refresh(url) })
	}
	wg.Wait()
}

// _refresh refreshes a URL.
func (r *requestRefresher) _refresh(url string) {
	req, err := http.NewRequest(http.MethodGet, url, nil) //nolint:noctx // safe source of URLs
	if err != nil {
		r.logger.error("Failed to create request for URL", url, err)
		return
	}
	req.Header.Set("User-Agent", r.userAgent)
	resp, err := r.client.Do(req)
	if err != nil {
		r.logger.error("Failed to refresh URL", url, err)
		return
	}
	defer resp.Body.Close()
	maxStatusCode := 400
	maxPanicStatusCode := 500
	if resp.StatusCode >= maxStatusCode {
		r.logger.error("URL return invalid status code", url, resp.StatusCode)
	}
	if r.config.panicOnServerError && resp.StatusCode >= maxPanicStatusCode {
		panic(fmt.Errorf("URL returned invalid status code >= 500. URL: %s", url))
	}
}

// newRequestRefresher creates a new request refresher.
func newRequestRefresher(config *config, logger loggerInterface) *requestRefresher {
	c := &http.Client{Timeout: config.timeout}
	return &requestRefresher{
		logger:    logger,
		userAgent: "Mozilla/5.0 (compatible; YandexBot/3.0; +http://yandex.com/bots)",
		client:    c,
		config:    config,
	}
}
