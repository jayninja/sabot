#!/bin/bash

# Build the server and client
echo "Building server and client..."
go build -o sabot-server cmd/server/main.go
go build -o sabot-client cmd/client/main.go

# Start the servers in the background
echo "Starting servers..."
./sabot-server -id 0 > server0.log 2>&1 &
SERVER0_PID=$!
./sabot-server -id 1 > server1.log 2>&1 &
SERVER1_PID=$!

# Wait for servers to start
echo "Waiting for servers to start..."
sleep 2

# Run a test client
echo "Running test client..."
echo "Please follow the prompts to register and test the Sabot protocol."
echo "For server addresses, use 'localhost:8080' for server 0 and 'localhost:8081' for server 1."
echo "For testing, you can use a small number of clients (e.g., 10) and a send/receive rate of 1."
./sabot-client

# Clean up
echo "Cleaning up..."
kill $SERVER0_PID $SERVER1_PID
echo "Log files are available at server0.log and server1.log"

echo "Test complete."
