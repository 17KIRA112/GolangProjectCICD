#!/bin/bash

set -e

URL=${1:-http://localhost:8080}

echo "Running smoke tests against: $URL"

# Test health endpoint
echo "Testing health endpoint..."
curl -f -s -H "Content-Type: application/json" "$URL/health" | grep -q "healthy" || exit 1

# Test main endpoint
echo "Testing main endpoint..."
response=$(curl -s -H "Content-Type: application/json" "$URL/")
echo "$response" | grep -q "Hello from Go CI/CD Demo!" || exit 1

# Test metrics endpoint
echo "Testing metrics endpoint..."
curl -f -s "$URL/metrics" | grep -q "http_requests_total" || exit 1

# Test API endpoint
echo "Testing API endpoint..."
response=$(curl -s -H "Content-Type: application/json" "$URL/api/v1/random")
echo "$response" | grep -q "random_number" || exit 1

echo "✅ All smoke tests passed!"