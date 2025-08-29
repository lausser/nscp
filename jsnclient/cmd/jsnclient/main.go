package main

import (
	"fmt"
	"log"

	"jsnclient/internal/config"
	"jsnclient/internal/server"
)

func main() {
	fmt.Println("JSNClient is starting up...")

	// In a production application, this path would likely be configurable
	// via a command-line argument.
	configPath := "configs/nsclient.ini"

	// Load the application configuration from the INI file.
	cfg, err := config.LoadConfig(configPath)
	if err != nil {
		log.Fatalf("FATAL: Failed to load configuration from '%s': %v", configPath, err)
	}
	fmt.Println("Configuration loaded successfully.")

	// Create a new server instance with the loaded configuration.
	srv := server.NewServer(cfg)

	// Start the server and listen for incoming requests.
	// This is a blocking call.
	err = srv.Start()
	if err != nil {
		log.Fatalf("FATAL: Failed to start server: %v", err)
	}
}
