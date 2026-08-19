BINARY_NAME=codebreaker

build:
	@echo "Building $(BINARY_NAME)..."
	go build -o bin/$(BINARY_NAME) cmd/codebreaker/main.go

run: build
	@echo "Running $(BINARY_NAME)..."
	./bin/$(BINARY_NAME) -target dummy_target -v

clean:
	@echo "Cleaning up..."
	rm -rf bin/
	go clean

test:
	go test ./... -v