package api

import (
	"net/http"
	"strconv"
	"task-scheduler/internal/config"
	"task-scheduler/internal/models"
	"task-scheduler/internal/scheduler"
	"task-scheduler/internal/services"
	"task-scheduler/pkg/rabbitmq"
	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

type Server struct {
	router    *gin.Engine
	db        *gorm.DB
	scheduler *scheduler.Scheduler
	service   *services.TaskService
	rabbit    *rabbitmq.Client
}

func NewServer(cfg *config.Config) *Server {
	db := initDB(cfg.MySQLDSN)
	rabbit, _ := rabbitmq.NewClient(cfg.RabbitMQURL)
	sched := scheduler.NewScheduler(service, rabbit)

	return &Server{
		router:    gin.Default(),
		db:        db,
		scheduler: sched,
		service:   service,
		rabbit:    rabbit
		service:   service,
	}
}

func (s *Server) Run(addr string) error {
	s.setupRoutes()
	s.scheduler.Start()
	return s.router.Run(addr)
}

func (s *Server) setupRoutes() {
	api := s.router.Group("/api")
	{
		api.GET("/tasks", s.getTasks)
		api.POST("/tasks", s.createTask)
		api.DELETE("/tasks/:id", s.deleteTask)
	}
}

func (s *Server) getTasks(c *gin.Context) {
	var tasks []models.Task
	s.db.Find(&tasks)
	c.JSON(http.StatusOK, tasks)
}

func (s *Server) createTask(c *gin.Context) {
	var task models.Task
	if err := c.ShouldBindJSON(&task); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	s.db.Create(&task)
	s.scheduler.AddTask(&task)
	c.JSON(http.StatusCreated, task)
}

func (s *Server) deleteTask(c *gin.Context) {
	id, _ := strconv.Atoi(c.Param("id"))
	s.db.Delete(&models.Task{}, id)
	s.scheduler.RemoveTask(uint(id))
	c.JSON(http.StatusOK, gin.H{"message": "Task deleted"})
}

func initDB(dsn string) *gorm.DB {
	db, err := gorm.Open(mysql.Open(dsn), &gorm.Config{})
	if err != nil {
		panic("failed to connect database")
	}
	db.AutoMigrate(&models.Task{})
	return db
}