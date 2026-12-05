.PHONY: build test race cover clean install goldens

build:
	go build -o bin/go2ts ./cmd/go2ts

install:
	go install ./cmd/go2ts

test:
	go test ./...

race:
	go test -race ./...

cover:
	go test -cover ./...

clean:
	rm -rf bin

goldens:
	go test ./internal/golden/... -update
