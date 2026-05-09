package main

import (
	"log"
	"task-scheduler/internal/api"
	"task-scheduler/internal/config"
)

func main() {
	cfg := config.Load()
	server := api.NewServer(cfg)
	log.Fatal(server.Run(":8080"))
}