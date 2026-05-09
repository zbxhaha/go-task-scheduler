package rabbitmq

import (
	"log"
	amqp "github.com/rabbitmq/amqp091-go"
)

type Client struct {
	conn *amqp.Connection
	ch   *amqp.Channel
}

func NewClient(url string) (*Client, error) {
	conn, err := amqp.Dial(url)
	if err != nil {
		return nil, err
	}
	ch, err := conn.Channel()
	if err != nil {
		return nil, err
	}
	return &Client{conn: conn, ch: ch}, nil
}

func (c *Client) Publish(queue, message string) error {
	q, err := c.ch.QueueDeclare(queue, false, false, false, false, nil)
	if err != nil {
		return err
	}
	err = c.ch.Publish("", q.Name, false, false, amqp.Publishing{
		ContentType: "text/plain",
		Body:        []byte(message),
	})
	return err
}

func (c *Client) Consume(queue string) (<-chan amqp.Delivery, error) {
	q, err := c.ch.QueueDeclare(queue, false, false, false, false, nil)
	if err != nil {
		return nil, err
	}
	msgs, err := c.ch.Consume(q.Name, "", true, false, false, false, nil)
	return msgs, err
}

func (c *Client) Close() {
	c.ch.Close()
	c.conn.Close()
}