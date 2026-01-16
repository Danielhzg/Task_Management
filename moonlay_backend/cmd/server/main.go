package main

import (
	"log"
	"os"

	"backend-go/internal/config"
	"backend-go/internal/server"
)

func main() {
	cfg, err := config.Load()
	if err != nil {
		log.Fatalf("failed to load config: %v", err)
	}

	srv := server.New(cfg)

	if err := srv.Run(":" + cfg.HTTPPort); err != nil {
		log.Printf("server stopped with error: %v", err)
		os.Exit(1)
	}
}

