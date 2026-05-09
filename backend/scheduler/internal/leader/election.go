package leader

import (
	"context"
	"log"
	"time"
	clientv3 "go.etcd.io/etcd/client/v3"
	"go.etcd.io/etcd/client/v3/concurrency"
)

type Election struct {
	client   *clientv3.Client
	session  *concurrency.Session
	election *concurrency.Election
	isLeader bool
}

func NewElection(cli *clientv3.Client, prefix string) *Election {
	session, _ := concurrency.NewSession(cli.Client, concurrency.WithTTL(10))
	election := concurrency.NewElection(session, prefix)
	return &Election{
		client:   cli.Client,
		session:  session,
		election: election,
	}
}

func (e *Election) Start() {
	go func() {
		for {
			err := e.election.Campaign(context.Background(), "leader")
			if err != nil {
				log.Println("Campaign failed:", err)
				time.Sleep(5 * time.Second)
				continue
			}
			e.isLeader = true
			log.Println("Became leader")
			<-e.session.Done()
			e.isLeader = false
			log.Println("Lost leadership")
		}
	}()
}

func (e *Election) IsLeader() bool {
	return e.isLeader
}