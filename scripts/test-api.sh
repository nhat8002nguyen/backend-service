#!/bin/bash

# Test script for the backend service API

echo "Testing Backend Service API"
echo "=========================="

# Wait for service to be ready
echo "Waiting for service to be ready..."
sleep 5

# Test health endpoint
echo "Testing health endpoint..."
curl -s http://localhost:8080/api/v1/health | jq .

echo -e "\n"

# Test creating a user
echo "Creating a user..."
USER_RESPONSE=$(curl -s -X POST http://localhost:8080/api/v1/users \
  -H "Content-Type: application/json" \
  -d '{
    "name": "John Doe",
    "email": "john.doe@example.com"
  }')

echo $USER_RESPONSE | jq .

# Extract user ID
USER_ID=$(echo $USER_RESPONSE | jq -r '.id')
echo "Created user with ID: $USER_ID"

echo -e "\n"

# Test getting the user
echo "Getting user by ID..."
curl -s http://localhost:8080/api/v1/users/$USER_ID | jq .

echo -e "\n"

# Test listing users
echo "Listing users..."
curl -s http://localhost:8080/api/v1/users | jq .

echo -e "\n"

# Test updating the user
echo "Updating user..."
curl -s -X PUT http://localhost:8080/api/v1/users/$USER_ID \
  -H "Content-Type: application/json" \
  -d '{
    "name": "John Smith",
    "email": "john.smith@example.com"
  }' | jq .

echo -e "\n"

# Test getting updated user
echo "Getting updated user..."
curl -s http://localhost:8080/api/v1/users/$USER_ID | jq .

echo -e "\n"

# Test deleting the user
echo "Deleting user..."
curl -s -X DELETE http://localhost:8080/api/v1/users/$USER_ID

echo -e "\n"

# Test getting deleted user (should return 404)
echo "Getting deleted user (should return 404)..."
curl -s http://localhost:8080/api/v1/users/$USER_ID | jq .

echo -e "\n"
echo "API tests completed!"
