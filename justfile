# Recursive static analysis.
vet:
    go vet ./...

# Build all files recursively.
build:
    go build ./...

# Test project with debug enabled.
test:
    go test -race ./...

# Run the main entry point.
run:
    go run cmd/lockness/main.go

# List files that are not well formatted.
format-awaiting:
    gofmt -l .
