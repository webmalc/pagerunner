package main

type LoggerInterface interface {
	Info(message string, args ...any)
	Error(message string, args ...any)
}

type RunnerInterface interface {
	Run(args []string) error
}

type UrlsProvider interface {
	Run(path string, ch chan<- string)
}

type Refresher interface {
	Run(ch <-chan string)
}
