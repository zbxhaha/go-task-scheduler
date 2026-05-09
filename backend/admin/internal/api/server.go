package api

import (
	"net/http"
	"time"
	"task-scheduler/internal/config"
	"task-scheduler/internal/models"
	"task-scheduler/internal/services"
	"github.com/gin-gonic/gin"
	"github.com/golang-jwt/jwt/v4"
	"gorm.io/driver/mysql"
	"gorm.io/gorm"
)

type Server struct {
	router *gin.Engine
	db     *gorm.DB
	cfg    *config.Config
}

func NewServer(cfg *config.Config) *Server {
	db := initDB(cfg.MySQLDSN)
	server := &Server{
		router: gin.Default(),
		db:     db,
		cfg:    cfg,
	}
	server.setupRoutes()
	return server
}

func (s *Server) Run(addr string) error {
	return s.router.Run(addr)
}

func (s *Server) setupRoutes() {
	s.router.POST("/api/login", s.login)

	api := s.router.Group("/api")
	api.Use(s.authRequired())
	{
		api.GET("/tasks", s.getTasks)
		api.POST("/tasks", s.createTask)
		api.DELETE("/tasks/:id", s.deleteTask)
		api.GET("/logs", s.getLogs)
		api.GET("/nodes", s.getNodes)
		api.GET("/users", s.getUsers)
		api.POST("/users", s.createUser)
	}
}

func (s *Server) authRequired() gin.HandlerFunc {
	return func(c *gin.Context) {
		tokenString := c.GetHeader("Authorization")
		if tokenString == "" {
			c.AbortWithStatusJSON(401, gin.H{"error": "Unauthorized"})
			return
		}
		token, err := jwt.Parse(tokenString, func(token *jwt.Token) (interface{}, error) {
			return []byte(s.cfg.JWTSecret), nil
		})
		if err != nil || !token.Valid {
			c.AbortWithStatusJSON(401, gin.H{"error": "Invalid token"})
			return
		}
		c.Next()
	}
}

func (s *Server) login(c *gin.Context) {
	var input struct {
		Username string `json:"username"`
		Password string `json:"password"`
	}
	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(400, gin.H{"error": err.Error()})
		return
	}
	var user models.User
	s.db.Where("username = ?", input.Username).First(&user)
	if user.ID == 0 || !services.CheckPassword(input.Password, user.Password) {
		c.JSON(401, gin.H{"error": "Invalid credentials"})
		return
	}
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, jwt.MapClaims{
		"user_id": user.ID,
		"exp":     time.Now().Add(time.Hour * 24).Unix(),
	})
	tokenString, _ := token.SignedString([]byte(s.cfg.JWTSecret))
	c.JSON(200, gin.H{"token": tokenString})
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
	c.JSON(http.StatusCreated, task)
}

func (s *Server) deleteTask(c *gin.Context) {
	id := c.Param("id")
	s.db.Delete(&models.Task{}, id)
	c.JSON(http.StatusOK, gin.H{"message": "Task deleted"})
}

func (s *Server) getLogs(c *gin.Context) {
	var logs []models.Log
	s.db.Find(&logs)
	c.JSON(http.StatusOK, logs)
}

func (s *Server) getNodes(c *gin.Context) {
	var nodes []models.Node
	s.db.Find(&nodes)
	c.JSON(http.StatusOK, nodes)
}

func (s *Server) getUsers(c *gin.Context) {
	var users []models.User
	s.db.Find(&users)
	c.JSON(http.StatusOK, users)
}

func (s *Server) createUser(c *gin.Context) {
	var user models.User
	if err := c.ShouldBindJSON(&user); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	hashed, err := services.HashPassword(user.Password)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to hash password"})
		return
	}
	user.Password = hashed
	s.db.Create(&user)
	c.JSON(http.StatusCreated, user)
}

func initDB(dsn string) *gorm.DB {
	db, err := gorm.Open(mysql.Open(dsn), &gorm.Config{})
	if err != nil {
		panic("failed to connect database")
	}
	db.AutoMigrate(&models.Task{}, &models.Log{}, &models.Node{}, &models.User{})
	return db
}