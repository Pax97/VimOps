BINARY := vops
VERSION ?= 1.0.0

.PHONY: build run test cover clean check-env

build:
	go build -ldflags "-X main.Version=$(VERSION)" -o $(BINARY) ./cmd/vops

run: build
	./$(BINARY)

test:
	go test -v ./...

cover:
	go test -cover ./...

check-env: build
	./$(BINARY) --check-env

clean:
	rm -f $(BINARY)
