BIN := lernwerft

.PHONY: all build test vet run install clean

all: vet test build

build:
	go build -o $(BIN) .

test:
	go test ./...

vet:
	go vet ./...

run: build
	./$(BIN)

install:
	go install .

clean:
	rm -f $(BIN)
	go clean
