.PHONY: test lint build clean

test:
	go test -v -race -count=1 ./...

lint:
	golangci-lint run ./...

build:
	go build ./...

clean:
	go clean -cache
	rm -rf bin/
