.PHONY:  test testv testl testall coverage threshold clean lint install_mockery install_overcover install_libs
GOCMD=go
GOBUILD=$(GOCMD) build
GOCLEAN=$(GOCMD) clean
GORUN=$(GOCMD) run .
GOCOV=$(GOCMD) tool cover -html=coverage.filtered.out
GOTEST=$(GOCMD) test -tags test -short
GOGET=$(GOCMD) get
BINARY_NAME=pagerunner

all: build

build:
	$(GOBUILD) -o $(BINARY_NAME) -v

test:
	GOENV=test $(GOTEST) ./... -coverprofile=coverage.out
	cat coverage.out | grep -v "mock" | grep -v "bindatafs" > coverage.filtered.out

testv:
	GOENV=test $(GOTEST) -v ./... -coverprofile=coverage.out
	cat coverage.out | grep -v "mock" | grep -v "bindatafs" > coverage.filtered.out

testl: testv lint

testall: test lint threshold

coverage:
	$(GOCOV)

threshold:
	overcover --coverprofile coverage.filtered.out --threshold 80 --summary


clean:
	$(GOCLEAN)
	rm -f $(BINARY_NAME)

lint:
	golangci-lint run ./...

install_mockery:
	go install github.com/vektra/mockery/v2@v2.50.0

install_overcover:
	go install github.com/klmitch/overcover@latest

install_libs: install_mockery install_overcover install_air
