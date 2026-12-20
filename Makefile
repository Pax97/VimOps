BINARY := vimmaster

.PHONY: build run test clean check-env

build:
	go build -o $(BINARY) ./cmd/vimmaster

run: build
	./$(BINARY)

test:
	go test -v ./...

check-env: build
	./$(BINARY) --check-env

clean:
	rm -f $(BINARY)
