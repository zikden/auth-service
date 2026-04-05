package main

import (
	"auth_service/internal/config"
	"auth_service/internal/grpc"
	"log"
)

func main() {
	// Load configuration
	cfg, err := config.LoadConfig()
	if err != nil {
		log.Fatalf("Failed to load configuration: %v", err)
	}

	// Initialize gRPC server
	server, err := grpc.NewServer(cfg)
	if err != nil {
		log.Fatalf("Failed to initialize gRPC server: %v", err)
	}

	// Start server
	if err := server.Start(); err != nil {
		log.Fatalf("Failed to start server: %v", err)
	}
}
