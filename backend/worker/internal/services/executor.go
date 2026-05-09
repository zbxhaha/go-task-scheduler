package services

import (
	"net/http"
	"os/exec"
	"task-scheduler/internal/models"
)

type Executor struct{}

func NewExecutor() *Executor {
	return &Executor{}
}

func (e *Executor) Execute(task *models.Task) error {
	if task.Type == "http" {
		resp, err := http.Get(task.Command)
		if err != nil {
			return err
		}
		resp.Body.Close()
		return nil
	} else {
		cmd := exec.Command("sh", "-c", task.Command)
		return cmd.Run()
	}
}