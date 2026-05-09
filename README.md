# 分布式定时任务调度平台

这是一个基于Go和Vue的微服务分布式定时任务调度平台，支持高并发任务执行、任务解耦和云原生部署。

## 技术栈

- **后端**: Go, Gin, Gorm, MySQL, Redis, Etcd, gRPC, RabbitMQ
- **前端**: Vue3, Element Plus
- **部署**: Docker, Docker Compose

## 功能特性

- 分布式任务调度
- 高可用架构
- 任务管理界面
- 支持Cron表达式
- 基于GMP模型的高并发执行

## 快速开始

1. 克隆项目
2. 启动服务: `docker-compose up -d`
3. 访问前端: http://localhost:3000

## 架构说明

- backend/: Go后端服务
- frontend/: Vue前端界面
- docker-compose.yml: 完整环境配置