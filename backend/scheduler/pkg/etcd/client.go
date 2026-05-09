package etcd

import (
	"context"
	"log"
	"time"
	clientv3 "go.etcd.io/etcd/client/v3"
)

type Client struct {
	*clientv3.Client
}

func NewClient(endpoints []string) (*Client, error) {
	cli, err := clientv3.New(clientv3.Config{
		Endpoints:   endpoints,
		DialTimeout: 5 * time.Second,
	})
	if err != nil {
		return nil, err
	}
	return &Client{cli}, nil
}

func (c *Client) RegisterService(name, addr string) error {
	key := "/services/" + name
	value := addr
	lease, err := c.Grant(context.TODO(), 10)
	if err != nil {
		return err
	}
	_, err = c.Put(context.TODO(), key, value, clientv3.WithLease(lease.ID))
	if err != nil {
		return err
	}
	ch, err := c.KeepAlive(context.TODO(), lease.ID)
	if err != nil {
		return err
	}
	go func() {
		for {
			select {
			case <-ch:
			case <-time.After(5 * time.Second):
				log.Println("Keep alive failed")
				return
			}
		}
	}()
	return nil
}