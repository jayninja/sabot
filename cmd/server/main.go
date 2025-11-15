package main

import (
	"flag"
	"log"
	"sabot/pkg/server"
)

func main() {
	// Parse command line flags
	serverID := flag.Int("id", 0, "Server ID (0-based)")
	flag.Parse()

	log.Printf("Starting Sabot server with ID %d...", *serverID)
	
	// Create and run the server with the specified ID
	server := server.NewServer(*serverID)
	server.Run()
}
