package services

import (
	"log"
	"os/exec"
	"task-scheduler/internal/models"
)

type TaskService struct{}

func NewTaskService() *TaskService {
	return &TaskService{}
}

func (s *TaskService) ExecuteTask(task *models.Task) error {
	cmd := exec.Command("sh", "-c", task.Command)
	output, err := cmd.CombinedOutput()
	if err != nil {
		log.Printf("Task execution failed: %s", string(output))
		return err
	}
	log.Printf("Task executed successfully: %s", string(output))
	return nil
}