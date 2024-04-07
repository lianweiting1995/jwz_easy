package queue

import (
	"context"
	"time"
)

type IQueue interface {
	Init(ctx context.Context, jobs map[string]any) error
	SendJob(ctx context.Context, queueName string, data any) error
	SendDelayJob(ctx context.Context, queueName string, data any, delay time.Duration) error
}

type Queue struct {
	factory IQueue
}

// NewQueue 实例化
func NewQueue() Queue {
	return Queue{
		factory: newAsynq(),
	}
}

// Init 加载初始化
func (q Queue) Init(ctx context.Context, jobs map[string]any) error {
	return q.factory.Init(ctx, jobs)
}

// SendJob 投递
func (q Queue) SendJob(ctx context.Context, queueName string, data any) error {
	return q.factory.SendJob(ctx, queueName, data)
}

// SendDelayJob 投递延迟队列
func (q Queue) SendDelayJob(ctx context.Context, queueName string, data any, delay time.Duration) error {
	return q.factory.SendDelayJob(ctx, queueName, data, delay)
}
