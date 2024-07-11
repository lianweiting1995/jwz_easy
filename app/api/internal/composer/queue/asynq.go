package queue

import (
	"context"
	"encoding/json"
	"jwz_easy/app/api/internal/helper"
	"sync"
	"time"

	"github.com/gogf/gf/v2/frame/g"
	"github.com/hibiken/asynq"
)

type AsynqCfg struct {
	Address     string           `json:"address"`
	Db          int              `json:"db"`
	Pass        string           `json:"pass"`
	MaxRetry    int              `json:"max_retry"`
	RetryTime   time.Duration    `json:"retry_time"`
	Timeout     time.Duration    `json:"timeout"`
	Jobs        []AsynqJobConfig `json:"jobs"`
	Concurrency int              `json:"concurrency"`
}

type AsynqJobConfig struct {
	Name      string        `json:"name"`
	MaxRetry  int           `json:"max_retry"`
	RetryTime time.Duration `json:"retry_time"`
	Queue     int           `json:"queue"`
}

var cfg AsynqCfg

// retryTimes 重试间隔
var retryTimes = map[string]time.Duration{}

// maxRetries 最大重试次数
var maxRetries sync.Map

// queues 运行队列
var queues = map[string]int{}

type asynqQueue struct {
	c *asynq.Client
}

type job interface {
	Handle(context.Context, *asynq.Task) error
}

// Init 初始化
func (a *asynqQueue) Init(ctx context.Context, jobs map[string]any) error {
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

	for _, val := range cfg.Jobs {
		retryTimes[val.Name] = val.RetryTime
		maxRetries.Store(val.Name, val.MaxRetry)
		queues[val.Name] = val.Queue
	}

	mux := asynq.NewServeMux()

	for name, handle := range jobs {
		if handleJob, ok := handle.(job); ok {
			mux.HandleFunc(name, handleJob.Handle)
		}
	}
	l := helper.Logger{
		Ctx: ctx,
	}
	srv := asynq.NewServer(
		opt,
		asynq.Config{
			// Specify how many concurrent workers to use
			Concurrency: cfg.Concurrency,
			Queues:      queues,
			Logger:      l,
			RetryDelayFunc: func(n int, e error, t *asynq.Task) time.Duration {
				retryTime, ok := retryTimes[t.Type()]
				if !ok {
					retryTime = cfg.RetryTime
				}

				return retryTime * time.Second
			},
		},
	)

	return srv.Run(mux)
}

// client 获取客户端
func (a *asynqQueue) client(ctx context.Context) (*asynq.Client, error) {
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

	for _, val := range cfg.Jobs {
		maxRetries.Store(val.Name, val.MaxRetry)
	}

	a.c = asynq.NewClient(opt)

	return a.c, nil
}

// SendJob 立刻投递处理
func (a *asynqQueue) SendJob(ctx context.Context, queueName string, data any) error {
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

	_, err = c.Enqueue(task,
		asynq.MaxRetry(a.getMaxRetry(queueName)),
		asynq.Timeout(time.Second*cfg.Timeout),
		asynq.Queue(queueName),
	)

	return err
}

func (a *asynqQueue) getMaxRetry(queueName string) int {
	maxRetry, ok := maxRetries.Load(queueName)
	if !ok {
		maxRetry = cfg.MaxRetry
	}

	return maxRetry.(int)
}

// SendDelayJob 延迟处理
func (a *asynqQueue) SendDelayJob(ctx context.Context, queueName string, data any, delay time.Duration) error {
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

	_, err = c.Enqueue(task,
		asynq.ProcessIn(delay),
		asynq.Timeout(time.Second*cfg.Timeout),
		asynq.Queue(queueName),
		asynq.MaxRetry(a.getMaxRetry(queueName)),
	)

	return err
}

// newAsynq 实例化
func newAsynq() IQueue {
	return &asynqQueue{}
}
