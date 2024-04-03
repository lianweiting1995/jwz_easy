package queue

import (
	"context"
	"time"
)

type IQueue interface {
	Init(ctx context.Context) error
	SendJob(ctx context.Context, queueName string, data []byte) error
	SendDelayJob(ctx context.Context, queueName string, data []byte, delay time.Duration) error
}

type Queue struct {
	factory IQueue
}

// NewQueue 实例化
func NewQueue(ctx context.Context) Queue {
	return Queue{
		factory: newAsynq(ctx),
	}
}

// Init 加载初始化
func (q Queue) Init(ctx context.Context) error {
	return q.factory.Init(ctx)
}

// SendJob 投递
func (q Queue) SendJob(ctx context.Context, queueName string, data []byte) error {
	return q.factory.SendJob(ctx, queueName, data)
}

// SendDelayJob 投递延迟队列
func (q Queue) SendDelayJob(ctx context.Context, queueName string, data []byte, delay time.Duration) error {
	return q.factory.SendDelayJob(ctx, queueName, data, delay)
}
