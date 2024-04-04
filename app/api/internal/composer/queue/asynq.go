package queue

import (
	"context"
	"jwz_easy/app/api/internal/job"
	"time"

	"github.com/gogf/gf/v2/frame/g"
	"github.com/hibiken/asynq"
)

type AsynqCfg struct {
	Address string `json:"address"`
	Db      int    `json:"db"`
	Pass    string `json:"pass"`
}

type asynqQueue struct {
	c *asynq.Client
}

// Init 初始化
func (a asynqQueue) Init(ctx context.Context) error {
	config, err := g.Cfg().Get(ctx, "asynq")
	if err != nil {
		panic(err)
	}
	var cfg AsynqCfg
	err = config.Scan(&cfg)
	if err != nil {
		return err
	}
	opt := asynq.RedisClientOpt{
		Addr:     cfg.Address,
		DB:       cfg.Db,
		Password: cfg.Pass,
	}

	srv := asynq.NewServer(
		opt,
		asynq.Config{
			// Specify how many concurrent workers to use
			Concurrency: 10,
		},
	)

	mux := asynq.NewServeMux()
	for name, handle := range job.Jobs {
		mux.HandleFunc(name, handle.Handle)
	}

	return srv.Run(mux)
}

// client 获取客户端
func (a asynqQueue) client(ctx context.Context) (*asynq.Client, error) {
	if a.c != nil {
		return a.c, nil
	}
	config, err := g.Cfg().Get(ctx, "asynq")
	if err != nil {
		panic(err)
	}
	var cfg AsynqCfg
	err = config.Scan(&cfg)
	if err != nil {
		return nil, err
	}
	opt := asynq.RedisClientOpt{
		Addr:     cfg.Address,
		DB:       cfg.Db,
		Password: cfg.Pass,
	}

	return asynq.NewClient(opt), nil
}

// SendJob 立刻投递处理
func (a asynqQueue) SendJob(ctx context.Context, queueName string, data []byte) error {
	task := asynq.NewTask(queueName, nil)
	c, err := a.client(ctx)
	if err != nil {
		return err
	}
	_, err = c.Enqueue(task)

	return err
}

// SendDelayJob 延迟处理
func (a asynqQueue) SendDelayJob(ctx context.Context, queueName string, data []byte, delay time.Duration) error {
	c, err := a.client(ctx)
	if err != nil {
		return err
	}
	task := asynq.NewTask(queueName, nil)
	_, err = c.Enqueue(task, asynq.ProcessIn(delay))

	return err
}

// newAsynq 实例化
func newAsynq(ctx context.Context) IQueue {
	return asynqQueue{}
}
