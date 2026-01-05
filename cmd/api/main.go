package main

import (
	"fmt"
	"os"

	"github.com/charmbracelet/log"
	"github.com/jlargs64/yap/internal/server"
	"github.com/joho/godotenv"
	_ "github.com/lib/pq"
)

func main() {
	// Read from .env file
	err := godotenv.Load(".env")
	if err != nil {
		log.Warn("Could not load .env file, using env path instead", "err", err)
	}

	// Get env variables
	env := os.Getenv("ENV")
	port := os.Getenv("PORT")
	dbURL := os.Getenv("DB_URL")
	jwtSecret := os.Getenv("JWT_SECRET")

	// Create a new server instance
	s, err := server.New(
		server.WithEnv(env),
		server.WithPort(port),
		server.WithDBURL(dbURL),
		server.WithJWTSecret(jwtSecret),
	)
	if err != nil {
		log.Fatal("could not create a new server", "err", err)
	}

	// Set the log level
	log.Info(fmt.Sprintf("Running in %v env setting", s.Env))
	if s.Env == server.DevEnv {
		log.SetLevel(log.DebugLevel)
	}

	// Start the server
	log.Info("Attempting to start the server...")
	s.Start()
}
