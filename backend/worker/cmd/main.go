package main

import (
	"log"
	"task-scheduler/internal/config"
	"task-scheduler/internal/models"
	"task-scheduler/internal/services"
	"task-scheduler/pkg/rabbitmq"
)

func main() {
	cfg := config.Load()
	rabbit, err := rabbitmq.NewClient(cfg.RabbitMQURL)
	if err != nil {
		log.Fatal(err)
	}
	defer rabbit.Close()

	service := services.NewTaskService()

	msgs, err := rabbit.Consume("tasks")
	if err != nil {
		log.Fatal(err)
	}

	for msg := range msgs {
		command := string(msg.Body)
		log.Printf("Executing command: %s", command)
		task := &models.Task{Command: command}
		service.ExecuteTask(task)
	}
}