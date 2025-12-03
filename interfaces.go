package main

type loggerInterface interface {
	info(message string, args ...any)
	error(message string, args ...any)
}

type runnerInterface interface {
	run(args []string) error
}

type urlsProvider interface {
	run(path string, ch chan<- string)
}

type refresher interface {
	run(ch <-chan string)
}
