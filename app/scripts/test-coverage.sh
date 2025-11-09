#!/bin/bash
# Test coverage script for authentication tests
# Generates HTML coverage report

set -e

echo "Running tests with coverage..."
go test ./... -coverprofile=coverage.out -covermode=atomic -coverpkg=./pkg/...

echo "Generating coverage report..."
go tool cover -html=coverage.out -o coverage.html

echo "Coverage summary:"
go tool cover -func=coverage.out | tail -1

echo ""
echo "Coverage report generated:"
echo "  - coverage.out (machine-readable)"
echo "  - coverage.html (human-readable)"
echo ""
echo "Open coverage.html in a browser to view detailed coverage"