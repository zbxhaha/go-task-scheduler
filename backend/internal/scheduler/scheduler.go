package scheduler

import (
	"log"
	"sync"
	"time"
	"github.com/robfig/cron/v3"
	"task-scheduler/internal/models"
	"task-scheduler/internal/services"
	"task-scheduler/pkg/rabbitmq"
)

type Scheduler struct {
	cron    *cron.Cron
	tasks   map[uint]*models.Task
	mutex   sync.RWMutex
	service *services.TaskService
	rabbit  *rabbitmq.Client
}
, rabbit *rabbitmq.Client) *Scheduler {
	return &Scheduler{
		cron:    cron.New(),
		tasks:   make(map[uint]*models.Task),
		service: service,
		rabbit:  rabbitp[uint]*models.Task),
		service: service,
	}
}

func (s *Scheduler) Start() {
	s.cron.Start()
	log.Println("Scheduler started")
}

func (s *Scheduler) Stop() {
	ctx := s.cron.Stop()
	<-ctx.Done()
	log.Println("Scheduler stopped")
}

func (s *Scheduler) AddTask(task *models.Task) error {
	s.mutex.Lock()
	defer s.mutex.Unlock()

	id, err := s.cron.AddFunc(task.CronExpr, func() {
		s.executeTask(task)
	})
	if err != nil {
		return err
	}
	task.ID = uint(id)
	s.tasks[task.ID] = task
	return nil
}

func (s *Scheduler) RemoveTask(id uint) {
	s.mutex.Lock()
	defer s.mutex.Unlock()

	if _, exists := s.tasks[id]; exists {
		s.cron.Remove(cron.EntryID(id))
		delete(s.tasks, id)
	}
}

func (s *Scheduler) executeTask(task *models.Task) {
	logPublish to RabbitMQ for distributed execution
	err := s.rabbit.Publish("tasks", task.Command)
	if err != nil {
		log.Printf("Error publish
		log.Printf("Error executing task %s: %v", task.Name, err)
	}
}