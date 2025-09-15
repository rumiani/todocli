#!/bin/bash

# Build the Go CLI app for Linux (current system)
echo "Building todocli for Linux..."
go build -o todocli_linux ./cmd/todocli/main.go

# Optional: Build for Windows
echo "Building todocli for Windows..."
GOOS=windows GOARCH=amd64 go build -o todocli_windows.exe ./cmd/todocli/main.go

# Optional: Build for macOS
echo "Building todocli for macOS..."
GOOS=darwin GOARCH=amd64 go build -o todocli_macos ./cmd/todocli/main.go

echo "Builds completed!"
