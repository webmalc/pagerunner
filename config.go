package main

import (
	"fmt"
	"time"

	"github.com/spf13/viper"
)

type config struct {
	rateLimit          time.Duration
	timeout            time.Duration
	panicOnServerError bool
	maxRequests        int
}

// newConfig creates and initializes a new config.
func newConfig() *config {
	config := &config{}
	err := config.init()
	if err != nil {
		panic(err)
	}
	config.rateLimit = viper.GetDuration("rate_limit")
	config.maxRequests = viper.GetInt("max_requests")
	config.timeout = viper.GetDuration("timeout")
	config.panicOnServerError = viper.GetBool("panic_on_server_error")

	return config
}

// init initializes the configuration.
func (c *config) init() error {
	viper.SetConfigName(".pagerunner")
	viper.AddConfigPath(".")
	err := viper.ReadInConfig()
	viper.SetDefault("rate_limit", "100s")
	viper.SetDefault("timeout", "60s")
	viper.SetDefault("max_requests", "10")
	viper.SetDefault("panic_on_server_error", false)
	if err != nil {
		return fmt.Errorf("viper error: %w", err)
	}
	return nil
}
