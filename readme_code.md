# 项目代码详细描述 - readme_code.md

## 项目概述
这是一个基于Go + Vue的分布式定时任务调度平台，使用微服务架构，支持高并发、解耦、扩容和高可用。核心技术栈：Go、Gin、Gorm、MySQL、Redis、Etcd、gRPC、RabbitMQ、Vue3、Element Plus、Docker。

## 目录结构
```
go_premission_dipatch/
├── backend/                          # Go后端微服务
│   ├── admin/                        # Admin微服务：提供RESTful API
│   │   ├── cmd/
│   │   │   └── main.go               # Admin服务入口
│   │   ├── internal/
│   │   │   ├── api/                  # API处理器
│   │   │   │   └── server.go         # Gin服务器，路由定义
│   │   │   ├── config/               # 配置管理
│   │   │   │   └── config.go         # 环境变量配置
│   │   │   ├── models/               # 数据模型
│   │   │   │   ├── task.go           # 任务模型
│   │   │   │   ├── log.go            # 执行日志模型
│   │   │   │   ├── node.go           # 节点模型
│   │   │   │   └── user.go           # 用户模型
│   │   │   └── services/             # 业务逻辑
│   │   │       └── task_service.go   # 任务服务
│   │   ├── pkg/                      # 共享包
│   │   │   ├── etcd/                 # Etcd客户端
│   │   │   │   └── client.go         # 服务注册发现
│   │   │   ├── rabbitmq/             # RabbitMQ客户端
│   │   │   │   └── client.go         # 消息队列
│   │   │   └── redis/                # Redis客户端
│   │   │       └── client.go         # 分布式锁
│   │   ├── go.mod                    # Go模块定义
│   │   └── Dockerfile                # Docker构建文件
│   ├── scheduler/                    # Scheduler调度中心
│   │   ├── cmd/
│   │   │   └── main.go               # Scheduler入口
│   │   ├── internal/
│   │   │   ├── scheduler/            # 调度逻辑
│   │   │   │   └── scheduler.go      # Cron解析、任务分发
│   │   │   ├── leader/               # Etcd选主
│   │   │   │   └── election.go       # 领导选举
│   │   │   └── config/               # 配置
│   │   ├── pkg/                      # 共享包（同上）
│   │   ├── go.mod
│   │   └── Dockerfile
│   └── worker/                       # Worker执行集群
│       ├── cmd/
│       │   └── main.go               # Worker入口
│       ├── internal/
│       │   ├── worker/               # 执行逻辑
│       │   │   └── worker.go         # 消息消费、任务执行
│       │   ├── config/
│       │   └── services/             # 执行服务
│       │       └── executor.go       # HTTP/命令执行器
│       ├── pkg/                      # 共享包
│       ├── go.mod
│       └── Dockerfile
├── frontend/                         # Vue前端
│   ├── src/
│   │   ├── components/               # 组件
│   │   │   ├── TaskForm.vue          # 任务表单
│   │   │   ├── LogTable.vue          # 日志表格
│   │   │   ├── NodeStatus.vue        # 节点状态
│   │   │   └── Monitor.vue           # 监控面板
│   │   ├── views/                    # 页面
│   │   │   ├── TaskManage.vue        # 任务管理
│   │   │   ├── LogManage.vue         # 日志管理
│   │   │   ├── NodeManage.vue        # 节点管理
│   │   │   ├── Dashboard.vue         # 监控面板
│   │   │   └── Login.vue             # 登录页面
│   │   ├── router/
│   │   │   └── index.js              # 路由配置
│   │   ├── store/                    # Vuex状态管理
│   │   │   └── index.js
│   │   └── main.js                   # Vue入口
│   ├── public/
│   ├── package.json                  # Node依赖
│   ├── index.html
│   └── Dockerfile
├── docker-compose.yml                # Docker Compose配置
├── README.md                         # 项目说明
├── .gitignore
├── op.log                            # 操作日志
└── .github/
    └── copilot-instructions.md       # Copilot指令
```

## 各部分详细描述

### 1. Admin微服务 (backend/admin)
- **功能**: 提供RESTful API，对接前端，管理任务、日志、节点、用户数据。实现CRUD操作和简单权限控制（账号密码登录）。
- **关键文件**:
  - `cmd/main.go`: 启动Gin服务器，初始化数据库、路由。
  - `internal/api/server.go`: 定义API路由，如/tasks, /logs, /nodes, /users, /login。
  - `internal/models/`: 定义GORM模型，关联数据库表。
  - `internal/services/task_service.go`: 业务逻辑，如任务状态更新。
- **权限控制**: 使用JWT或Session简单实现登录验证。

### 2. Scheduler调度中心 (backend/scheduler)
- **功能**: Etcd选主确保单点，Cron解析任务，时间到后分发到RabbitMQ。注册服务到Etcd。
- **关键文件**:
  - `cmd/main.go`: 启动调度器，连接Etcd、MySQL。
  - `internal/scheduler/scheduler.go`: 使用cron库，每秒扫描任务，计算下次执行，发布消息。
  - `internal/leader/election.go`: 使用Etcd lease实现领导选举，只有leader调度。
- **选主机制**: 多个Scheduler实例时，只有一个成为leader，避免重复调度。

### 3. Worker执行集群 (backend/worker)
- **功能**: 注册节点到Etcd，消费RabbitMQ队列，执行任务（HTTP请求或系统命令），上报结果。支持失败重试（死信队列，最多3次）。
- **关键文件**:
  - `cmd/main.go`: 启动worker，注册节点。
  - `internal/worker/worker.go`: 监听队列，获取任务，使用Redis锁防止重复执行。
  - `internal/services/executor.go`: 执行逻辑，支持HTTP (使用net/http) 和命令 (exec.Command)。
- **重试机制**: RabbitMQ配置死信交换机，失败任务重新入队。

### 4. 前端 (frontend)
- **技术**: Vue3 + Element Plus + Vue Router + Axios。
- **页面**:
  - TaskManage.vue: 新增/编辑/删除/禁用任务，支持Cron表达式和任务类型选择。
  - LogManage.vue: 查看执行日志，显示成功/失败、耗时、时间。
  - NodeManage.vue: 显示Worker节点状态，在线/离线。
  - Dashboard.vue: 监控CPU/内存、成功率（可选，使用图表库如ECharts）。
  - Login.vue: 账号密码登录。
- **API调用**: 使用Axios调用Admin API。

### 5. 中间件集成
- **MySQL**: 存储任务、日志、节点、用户数据。使用Gorm ORM。
- **Redis**: 分布式锁，防止多Worker重复执行。使用go-redis库。
- **Etcd**: 服务注册发现，Scheduler选主。使用etcd client v3。
- **RabbitMQ**: 任务队列，解耦Scheduler和Worker。支持死信队列重试。
- **Docker**: 每个服务打包为容器，Compose一键启动。

### 6. 配置和部署
- `docker-compose.yml`: 定义所有服务，网络、卷、环境变量。
- 环境变量: MYSQL_DSN, REDIS_ADDR, ETCD_ENDPOINTS, RABBITMQ_URL, GRPC_PORT等。
- 构建: 每个服务有Dockerfile，基于golang:alpine构建Go服务，node:alpine构建前端。

## 运行流程
1. 启动Docker Compose，所有服务启动。
2. 前端登录，管理任务。
3. Scheduler (leader) 扫描任务，分发到RabbitMQ。
4. Worker消费，执行任务，上报日志。
5. 支持多Worker扩容，Etcd保证高可用。

## 注意事项
- 所有Go服务共享pkg包。
- 前端使用代理到Admin API。
- 监控面板可选，使用Prometheus + Grafana可扩展。
- 安全: 生产环境添加HTTPS、加密等。