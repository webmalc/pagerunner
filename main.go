package main

// main is the entry point of the application.
func main() {
	config := newConfig()
	logger := newLogger()
	cmd := newCommandRouter(newRunner(
		newXMLProvider(logger),
		newRequestRefresher(config, logger),
		config,
	))
	cmd.run()
}
