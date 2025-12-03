package main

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
