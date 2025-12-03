package main

import (
	"compress/gzip"
	"encoding/xml"
	"io"
	"os"
	libpath "path"
	"strings"
	"sync"
)

// TODO: test it
type xmlProvider struct {
	logger loggerInterface
}

// run runs the XML provider to process sitemap files.
func (x *xmlProvider) run(path string, ch chan<- string) {
	x.logger.info("Got sitemaps directory path.", path)

	entries, err := os.ReadDir(path)
	if err != nil {
		panic(err)
	}

	var wg sync.WaitGroup
	for _, entry := range entries {
		if strings.HasSuffix(entry.Name(), ".xml.gz") {
			entry := entry
			wg.Go(func() { x.extractAndParse(libpath.Join(path, entry.Name()), ch) })
		}
	}
	wg.Wait()
	close(ch)
}

// extractAndParse extracts and parses a gzip XML file.
func (x *xmlProvider) extractAndParse(path string, ch chan<- string) {
	x.logger.info("Opening sitemap file", path)
	file, err := os.Open(path)
	if err != nil {
		panic(err)
	}
	defer file.Close()

	gz, err := gzip.NewReader(file)
	if err != nil {
		panic(err)
	}
	defer gz.Close()

	x.parse(gz, ch)
}

// parse parses XML data and sends URLs to channel.
func (x *xmlProvider) parse(reader io.Reader, ch chan<- string) {
	decoder := xml.NewDecoder(reader)
	var urlset URLset
	err := decoder.Decode(&urlset)
	if err != nil {
		panic(err)
	}
	for _, url := range urlset.URLs {
		ch <- url.Loc
	}
}

// newXMLProvider creates a new XML provider.
func newXMLProvider(logger loggerInterface) *xmlProvider {
	return &xmlProvider{logger: logger}
}
