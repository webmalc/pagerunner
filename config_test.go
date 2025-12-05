package main

import (
	"os"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
)

func _writeConfigFile(t *testing.T, content string) {
	d := t.TempDir()
	t.Chdir(d)
	os.WriteFile(".pagerunner.yml", []byte(content), 0o666)
}

func TestNewConfigDefaults(t *testing.T) {
	c := newConfig()
	assert.Equal(t, 100*time.Millisecond, c.rateLimit)
	assert.Equal(t, 60*time.Second, c.timeout)
	assert.Equal(t, 10, c.maxRequests)
	assert.False(t, c.panicOnServerError)
	assert.Contains(t, c.userAgent, "Yandex")
}

func TestNewConfigInavidConfigFile(t *testing.T) {
	_writeConfigFile(t, "invalid content")
	assert.Panics(t, func() { newConfig() })
}

func TestNewConfigValidConfigFile(t *testing.T) {
	_writeConfigFile(t, "timeout: 9999s")
	c := newConfig()
	// timeout is from the file
	assert.Equal(t, 9999*time.Second, c.timeout)
	// maxRequests still default
	assert.Equal(t, 10, c.maxRequests)
}
