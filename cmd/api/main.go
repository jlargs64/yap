package main

import (
	"github.com/charmbracelet/log"
	"github.com/jlargs64/yap/internal/server"
	"github.com/joho/godotenv"
	_ "github.com/lib/pq"
)

func main() {
	err := godotenv.Load(".env")
	if err != nil {
		log.Fatal("Could not load .env file:", err)
	}
	log.Info("Starting the server...")
	server := server.New()
	server.Start()
}
