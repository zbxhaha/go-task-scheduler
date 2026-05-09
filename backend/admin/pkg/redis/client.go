package redis

import (
	"context"
	"time"
	"github.com/go-redis/redis/v8"
)

type Client struct {
	*redis.Client
}

func NewClient(addr string) *Client {
	rdb := redis.NewClient(&redis.Options{
		Addr: addr,
	})
	return &Client{rdb}
}

func (c *Client) Lock(key string, ttl time.Duration) bool {
	return c.SetNX(context.Background(), key, "locked", ttl).Val()
}

func (c *Client) Unlock(key string) {
	c.Del(context.Background(), key)
}