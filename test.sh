#!/bin/bash

set -e
echo "Waiting for API to start..."
sleep 2

# Test Health Check
echo "--- Health Check (Expected: 200) ---"
curl -q http://localhost:8080/health
echo ""

# Test List Endpoint
echo "--- List Endpoint (Expected: 200) ---"
curl -q http://localhost:8080/list
echo ""

# Test Compare Endpoint
echo "--- Compare Endpoint (Expected: 422) ---"
curl -X GET http://localhost:8080/compare \
  -H "Content-Type: application/json" \
  -d '{"items": ["item1"]}'
echo ""

# Test Compare Endpoint
echo "--- Compare Endpoint (Expected: 404) ---"
curl -X GET http://localhost:8080/compare \
  -H "Content-Type: application/json" \
  -d '{"items": ["item1", "item2"]}'
echo ""

# Test Compare Endpoint
echo "--- Compare Endpoint (Expected: 404) ---"
curl -X GET http://localhost:8080/compare \
  -H "Content-Type: application/json" \
  -d '{"items": ["LG Gram 17", "Lenovo ThinkPad X1 Carbon", "Framework Laptop"]}'
echo ""

