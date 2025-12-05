package main

import (
	"errors"
	"fmt"
	"time"

	"github.com/spf13/viper"
)

type config struct {
	rateLimit          time.Duration
	timeout            time.Duration
	panicOnServerError bool
	maxRequests        int
	userAgent          string
}

// newConfig creates and initializes a new config.
func newConfig() *config {
	config := &config{}
	err := config._init()
	if err != nil {
		panic(err)
	}
	config.rateLimit = viper.GetDuration("rate_limit")
	config.maxRequests = viper.GetInt("max_requests")
	config.timeout = viper.GetDuration("timeout")
	config.panicOnServerError = viper.GetBool("panic_on_server_error")
	config.userAgent = viper.GetString("user_agent")

	return config
}

// init initializes the configuration.
func (c *config) _init() error {
	viper.Reset()
	viper.SetConfigName(".pagerunner")
	viper.AddConfigPath(".")
	viper.SetDefault("rate_limit", "100ms")
	viper.SetDefault("timeout", "60s")
	viper.SetDefault("max_requests", "10")
	viper.SetDefault("panic_on_server_error", false)
	viper.SetDefault(
		"user_agent", "Mozilla/5.0 (compatible; YandexBot/3.0; +http://yandex.com/bots)",
	)

	err := viper.ReadInConfig()
	if err != nil {
		// If config file is not found, that's OK - we'll use defaults
		var configNotFound viper.ConfigFileNotFoundError
		if errors.As(err, &configNotFound) {
			return nil
		}
		return fmt.Errorf("viper error: %w", err)
	}
	return nil
}
