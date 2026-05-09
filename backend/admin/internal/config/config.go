package config

import (
	"os"
)

type Config struct {
	MySQLDSN      string
	RedisAddr     string
	EtcdEndpoints []string
	RabbitMQURL   string
	JWTSecret     string
}

func Load() *Config {
	return &Config{
		MySQLDSN:      getEnv("MYSQL_DSN", "user:password@tcp(mysql:3306)/taskscheduler?charset=utf8mb4&parseTime=True&loc=Local"),
		RedisAddr:     getEnv("REDIS_ADDR", "localhost:6379"),
		EtcdEndpoints: []string{getEnv("ETCD_ENDPOINT", "localhost:2379")},
		RabbitMQURL:   getEnv("RABBITMQ_URL", "amqp://guest:guest@localhost:5672/"),
		JWTSecret:     getEnv("JWT_SECRET", "secret"),
	}
}

func getEnv(key, defaultValue string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return defaultValue
}