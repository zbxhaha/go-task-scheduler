package models

import (
	"time"
	"gorm.io/gorm"
)

type Task struct {
	ID          uint           `json:"id" gorm:"primaryKey"`
	Name        string         `json:"name" gorm:"not null"`
	CronExpr    string         `json:"cron_expr" gorm:"not null"`
	Command     string         `json:"command" gorm:"not null"`
	Type        string         `json:"type" gorm:"default:command"`
	Status      string         `json:"status" gorm:"default:active"`
	Retry       int            `json:"retry" gorm:"default:0"`
	CreatedAt   time.Time      `json:"created_at"`
	UpdatedAt   time.Time      `json:"updated_at"`
	DeletedAt   gorm.DeletedAt `json:"-" gorm:"index"`
}

type Log struct {
	ID         uint      `json:"id" gorm:"primaryKey"`
	TaskID     uint      `json:"task_id"`
	Status     string    `json:"status"`
	Duration   int       `json:"duration"`
	ExecutedAt time.Time `json:"executed_at"`
	Message    string    `json:"message"`
	CreatedAt  time.Time `json:"created_at"`
}

type Node struct {
	ID        uint      `json:"id" gorm:"primaryKey"`
	Name      string    `json:"name"`
	Address   string    `json:"address"`
	Status    string    `json:"status"`
	LastSeen  time.Time `json:"last_seen"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

type User struct {
	ID        uint      `json:"id" gorm:"primaryKey"`
	Username  string    `json:"username" gorm:"unique"`
	Password  string    `json:"-"` // hashed
	CreatedAt time.Time `json:"created_at"`
}