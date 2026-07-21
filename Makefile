# polyci build targets
.PHONY: build release test

build:
	go build -o polyci .

# stripped + reproducible-path binary for distribution
release:
	go build -trimpath -ldflags="-s -w" -o polyci .

test:
	go test -race ./...
