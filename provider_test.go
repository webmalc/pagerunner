package main

import (
	"bytes"
	"compress/gzip"
	"fmt"
	"os"
	libpath "path"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
)

type _testFile struct {
	name    string
	content string
}

func _writeFiles(t *testing.T, files []_testFile) string {
	d := t.TempDir()
	t.Chdir(d)
	for _, f := range files {
		os.WriteFile(f.name, []byte(f.content), 0o666)
	}

	return d
}

func _getProvider(t *testing.T) (*xmlProvider, *MockLoggerInterface) {
	l := NewMockLoggerInterface(t)
	return newXMLProvider(l), l
}

func _compressString(data string) string {
	var buf bytes.Buffer
	gz := gzip.NewWriter(&buf)
	_, err := gz.Write([]byte(data))
	if err != nil {
		panic(err)
	}
	err = gz.Close()
	if err != nil {
		panic(err)
	}
	return buf.String()
}

func TestNewXMLProvider(t *testing.T) {
	xml, l := _getProvider(t)
	assert.Equal(t, xml.logger, l)
}

func TestNewXMLProviderParse(t *testing.T) {
	xml, l := _getProvider(t)
	path := _writeFiles(t,
		[]_testFile{
			{"somefile.txt", "some content"},
			{"one.xml.gz", _compressString(`
<?xml version="1.0" encoding="UTF-8"?>
<urlset xmlns="http://www.sitemaps.org/schemas/sitemap/0.9">
  <url>
    <loc>https://example.com/1</loc>
  </url>
  <url>
    <loc>https://example.com/2</loc>
  </url>
</urlset>
`)},
			{"two.xml.gz", _compressString(`
<?xml version="1.0" encoding="UTF-8"?>
<urlset xmlns="http://www.sitemaps.org/schemas/sitemap/0.9">
  <url>
    <loc>https://example.com/3</loc>
  </url>
</urlset>
`)},
		})
	l.EXPECT().Info(mock.Anything, []any{path}).Return().Once()
	l.EXPECT().Info(
		mock.Anything, []any{libpath.Join(path, "one.xml.gz")}).Return().Once()
	l.EXPECT().Info(
		mock.Anything, []any{libpath.Join(path, "two.xml.gz")}).Return().Once()
	ch := make(chan string, 10)
	xml.Run(path, ch)

	result := []string{}
	for url := range ch {
		result = append(result, url)
	}
	for i := range 3 {
		assert.Contains(t, result, fmt.Sprintf("https://example.com/%d", i+1))
	}
}

func TestNewXMLProviderInvalidPathPanic(t *testing.T) {
	xml, l := _getProvider(t)
	path := libpath.Join(t.TempDir(), "some/invalid/path")
	l.EXPECT().Info(mock.Anything, []any{path}).Return().Once()
	assert.Panics(t, func() {
		xml.Run(path, make(chan string))
	})
}
