.PHONY: run dev build clean

# Run directory from the source
run:
	go run src/main.go

# Build binary
build:
	@echo "Building binary..."
	@rm -f notes-back
	go build -o notes-back ./src/main.go
	@echo "Build complete: ./notes-back" 

# Clean old builds
clean:
	@echo "Cleaning up..."
	rm -f notes-back

# Clean and build
build-clean:
	@make clean
	@make build