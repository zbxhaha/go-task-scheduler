package scheduler

import (
	"encoding/json"
	"log"
	"time"
	"github.com/robfig/cron/v3"
	"gorm.io/gorm"
	"task-scheduler/internal/models"
	"task-scheduler/pkg/rabbitmq"
)

type Scheduler struct {
	db     *gorm.DB
	rabbit *rabbitmq.Client
	cron   *cron.Cron
}

func NewScheduler(db *gorm.DB, rabbit *rabbitmq.Client) *Scheduler {
	return &Scheduler{
		db:     db,
		rabbit: rabbit,
		cron:   cron.New(),
	}
}

func (s *Scheduler) Start() {
	s.cron.Start()
	s.LoadTasks()
	log.Println("Scheduler started")
}

func (s *Scheduler) LoadTasks() {
	var tasks []models.Task
	s.db.Where("status = ?", "active").Find(&tasks)
	for _, task := range tasks {
		s.cron.AddFunc(task.CronExpr, func() {
			jsonTask, _ := json.Marshal(task)
			s.rabbit.Publish("tasks", string(jsonTask))
		})
	}
}