package main

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestNewCommandRouter(t *testing.T) {
	r := NewMockRunnerInterface(t)
	cmd := newCommandRouter(r)
	assert.Equal(t, r, cmd.preloader)
}

func TestCommandRouterRun(t *testing.T) {
	r := NewMockRunnerInterface(t)
	cmd := newCommandRouter(r)
	path := t.TempDir()
	r.EXPECT().Run([]string{path}).Return(nil).Once()
	cmd.rootCmd.SetArgs([]string{"preload", path})
	cmd.run()
}

func TestCommandRouterRunInvalidPath(t *testing.T) {
	r := NewMockRunnerInterface(t)
	cmd := newCommandRouter(r)
	t.Run("must panic with empty path", func(t *testing.T) {
		cmd.rootCmd.SetArgs([]string{"preload"})
		assert.Panics(t, cmd.run)
	})
	t.Run("must panic with invalid path", func(t *testing.T) {
		cmd.rootCmd.SetArgs([]string{"preload", "invalid_path/foo/bar"})
		assert.Panics(t, cmd.run)
	})
}
