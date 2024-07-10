package queue

import (
	"context"
	"encoding/json"
	"jwz_easy/app/api/internal/helper"
	"time"

	"github.com/gogf/gf/v2/frame/g"
	"github.com/hibiken/asynq"
)

type AsynqCfg struct {
	Address   string        `json:"address"`
	Db        int           `json:"db"`
	Pass      string        `json:"pass"`
	MaxRetry  int           `json:"max_retry"`
	RetryTime int           `json:"retry_time"`
	Timeout   time.Duration `json:"timeout"`
}

var cfg AsynqCfg

type asynqQueue struct {
	c *asynq.Client
}

type job interface {
	Handle(context.Context, *asynq.Task) error
}

// Init 初始化
func (a asynqQueue) Init(ctx context.Context, jobs map[string]any) error {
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

	queuesMap := map[string]int{}
	mux := asynq.NewServeMux()
	for name, handle := range jobs {
		if handleJob, ok := handle.(job); ok {
			mux.HandleFunc(name, handleJob.Handle)
		}
		queuesMap[name] = 20
	}
	l := helper.Logger{
		Ctx: ctx,
	}
	srv := asynq.NewServer(
		opt,
		asynq.Config{
			// Specify how many concurrent workers to use
			Concurrency: 20,
			Queues:      queuesMap,
			Logger:      l,
		},
	)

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
	err = config.Scan(&cfg)
	if err != nil {
		return nil, err
	}
	opt := asynq.RedisClientOpt{
		Addr:     cfg.Address,
		DB:       cfg.Db,
		Password: cfg.Pass,
	}

	a.c = asynq.NewClient(opt)

	return a.c, nil
}

// SendJob 立刻投递处理
func (a asynqQueue) SendJob(ctx context.Context, queueName string, data any) error {
	var (
		task    *asynq.Task
		payload []byte
		ok      bool
		err     error
	)
	if payload, ok = data.([]byte); !ok {
		payload, err = json.Marshal(data)
		if err != nil {
			return err
		}
	}
	task = asynq.NewTask(queueName, payload)

	c, err := a.client(ctx)
	if err != nil {
		return err
	}
	_, err = c.Enqueue(task, asynq.MaxRetry(cfg.MaxRetry), asynq.Timeout(time.Second*cfg.Timeout), asynq.Queue(queueName))

	return err
}

// SendDelayJob 延迟处理
func (a asynqQueue) SendDelayJob(ctx context.Context, queueName string, data any, delay time.Duration) error {
	c, err := a.client(ctx)
	if err != nil {
		return err
	}
	var (
		task    *asynq.Task
		payload []byte
		ok      bool
	)
	if payload, ok = data.([]byte); !ok {
		payload, err = json.Marshal(data)
		if err != nil {
			return err
		}
	}
	task = asynq.NewTask(queueName, payload)

	_, err = c.Enqueue(task, asynq.ProcessIn(delay), asynq.Timeout(time.Second*cfg.Timeout), asynq.Queue(queueName))

	return err
}

// newAsynq 实例化
func newAsynq() IQueue {
	return asynqQueue{}
}
