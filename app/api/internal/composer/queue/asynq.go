package queue

import (
	"context"
	"fmt"
	"time"

	"github.com/gogf/gf/v2/frame/g"
	"github.com/hibiken/asynq"

	"jwz_easy/app/api/internal/job"
)

type AsynqCfg struct {
	Address     string
	Db          int
	Pass        string
	IdleTimeout int
}

type asynqQueue struct {
	client *asynq.Client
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
	fmt.Printf("cfg is : [%+v]", cfg)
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
	a.client = asynq.NewClient(opt)

	return srv.Run(mux)
}

// SendJob 立刻投递处理
func (a asynqQueue) SendJob(ctx context.Context, queueName string, data []byte) error {
	task := asynq.NewTask(queueName, nil)
	_, err := a.client.Enqueue(task)

	return err
}

// SendDelayJob 延迟处理
func (a asynqQueue) SendDelayJob(ctx context.Context, queueName string, data []byte, delay time.Duration) error {
	task := asynq.NewTask(queueName, nil)
	_, err := a.client.Enqueue(task, asynq.ProcessIn(delay))

	return err
}

// newAsynq 实例化
func newAsynq(ctx context.Context) IQueue {
	return asynqQueue{}
}
