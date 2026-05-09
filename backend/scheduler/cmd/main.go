package main

import (
	"log"
	"task-scheduler/internal/config"
	"task-scheduler/internal/leader"
	"task-scheduler/internal/scheduler"
	"task-scheduler/pkg/etcd"
	"task-scheduler/pkg/rabbitmq"
	"gorm.io/driver/mysql"
	"gorm.io/gorm"
)

func main() {
	cfg := config.Load()
	db, _ := gorm.Open(mysql.Open(cfg.MySQLDSN), &gorm.Config{})
	etcdCli, _ := etcd.NewClient(cfg.EtcdEndpoints)
	rabbit, _ := rabbitmq.NewClient(cfg.RabbitMQURL)
	leader := leader.NewElection(etcdCli, "scheduler")
	leader.Start()
	sched := scheduler.NewScheduler(db, rabbit)
	if leader.IsLeader() {
		sched.Start()
	}
	select {}
}