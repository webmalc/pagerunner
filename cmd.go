package main

import (
	"errors"

	"github.com/asaskevich/govalidator"
	"github.com/spf13/cobra"
)

// validateArgs validates the command arguments.
func validateArgs(_ *cobra.Command, args []string) error {
	if len(args) != 1 {
		return errors.New("path is no provided")
	}
	isFile, _ := govalidator.IsFilePath(args[0])
	if !isFile {
		return errors.New("path is no valid")
	}
	return nil
}

type commandRouter struct {
	rootCmd   *cobra.Command
	preloader runnerInterface
}

// preload preloads pages based on command args.
func (r *commandRouter) preload(_ *cobra.Command, args []string) {
	err := r.preloader.run(args)
	if err != nil {
		panic(err)
	}
}

// Run the router.
func (r *commandRouter) run() {
	r.rootCmd.AddCommand(
		&cobra.Command{
			Use:   "preload {path to directory with sitemap files}. Example preload: /home/sitemaps/",
			Short: "Preload pages",
			Args:  validateArgs,
			Run:   r.preload,
		},
	)
	err := r.rootCmd.Execute()
	if err != nil {
		panic(err)
	}
}

// newCommandRouter creates a new command router.
func newCommandRouter(
	preloader runnerInterface,
) commandRouter {
	return commandRouter{
		rootCmd:   &cobra.Command{Use: "pagerunner"},
		preloader: preloader,
	}
}
