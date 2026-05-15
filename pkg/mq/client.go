package mq

import (
	"context"
	"fmt"
	"log"
	"time"

	amqp "github.com/rabbitmq/amqp091-go"
)

// 默认的 RabbitMQ 拓扑配置
const (
	ExchangeMessages = "novanexus.messages"
	QueuePush        = "push.queue"
	RoutingKeyNewMsg = "message.new"
)

// Client RabbitMQ 客户端，管理连接与信道。
type Client struct {
	conn    *amqp.Connection
	channel *amqp.Channel
	uri     string
}

// NewClient 创建 RabbitMQ 客户端并建立连接。
func NewClient(uri string) (*Client, error) {
	conn, err := amqp.Dial(uri)
	if err != nil {
		return nil, fmt.Errorf("连接 RabbitMQ 失败: %w", err)
	}
	ch, err := conn.Channel()
	if err != nil {
		conn.Close()
		return nil, fmt.Errorf("创建 Channel 失败: %w", err)
	}
	log.Println("[MQ] RabbitMQ 连接成功")
	return &Client{conn: conn, channel: ch, uri: uri}, nil
}

// DeclareExchange 声明 topic 类型的交换机。
func (c *Client) DeclareExchange(exchange string) error {
	return c.channel.ExchangeDeclare(
		exchange, "topic", true, false, false, false, nil,
	)
}

// DeclareQueue 声明持久化队列并绑定到交换机。
func (c *Client) DeclareQueue(queue, exchange, routingKey string) error {
	_, err := c.channel.QueueDeclare(queue, true, false, false, false, nil)
	if err != nil {
		return err
	}
	return c.channel.QueueBind(queue, routingKey, exchange, false, nil)
}

// Publish 发布一条消息到指定交换机。
func (c *Client) Publish(ctx context.Context, exchange, routingKey string, body []byte) error {
	return c.channel.PublishWithContext(ctx,
		exchange, routingKey,
		false, false,
		amqp.Publishing{
			DeliveryMode: amqp.Persistent,
			ContentType:  "application/json",
			Body:         body,
			Timestamp:    time.Now(),
		},
	)
}

// Consume 开始消费指定队列的消息，返回一个只读 channel。
func (c *Client) Consume(queue, consumerTag string) (<-chan amqp.Delivery, error) {
	return c.channel.Consume(
		queue, consumerTag,
		false, // auto-ack 关闭，手动确认
		false, false, false, nil,
	)
}

// Close 关闭 Channel 和连接。
func (c *Client) Close() {
	if c.channel != nil {
		c.channel.Close()
	}
	if c.conn != nil {
		c.conn.Close()
	}
	log.Println("[MQ] RabbitMQ 连接已关闭")
}

// Setup 初始化交换机、队列和绑定关系。
func (c *Client) Setup() error {
	if err := c.DeclareExchange(ExchangeMessages); err != nil {
		return fmt.Errorf("声明交换机失败: %w", err)
	}
	if err := c.DeclareQueue(QueuePush, ExchangeMessages, RoutingKeyNewMsg); err != nil {
		return fmt.Errorf("声明队列失败: %w", err)
	}
	log.Println("[MQ] 交换机与队列初始化完成")
	return nil
}
