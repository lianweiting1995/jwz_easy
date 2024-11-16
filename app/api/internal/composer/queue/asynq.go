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
	Username    string           `json:"username"`
	MaxRetry    int              `json:"max_retry"`
	RetryTime   time.Duration    `json:"retry_time"`
	Timeout     time.Duration    `json:"timeout"`
	Jobs        []AsynqJobConfig `json:"jobs"`
	Concurrency int              `json:"concurrency"`
}

type AsynqJobConfig struct {
	Name        string        `json:"name"`
	MaxRetry    int           `json:"max_retry"`
	RetryTime   time.Duration `json:"retry_time"`
	Queue       int           `json:"queue"`
	Concurrency int           `json:"concurrency"`
	Timeout     time.Duration `json:"timeout"`
}

var cfg AsynqCfg

// retryTimes 重试间隔
var retryTimes = map[string]time.Duration{}

// timeout 超时时间
var timeout sync.Map

// maxRetries 最大重试次数
var maxRetries sync.Map

// queues 运行队列
var queues = map[string]int{}

// concurrencies 运行的线程数
var concurrencies = map[string]int{}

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
		Username: cfg.Username,
	}

	for _, val := range cfg.Jobs {
		retryTimes[val.Name] = val.RetryTime
		maxRetries.Store(val.Name, val.MaxRetry)
		queues[val.Name] = val.Queue
		concurrencies[val.Name] = val.Concurrency

		curTimeout := cfg.Timeout
		if val.Timeout > 0 {
			curTimeout = val.Timeout
		}
		timeout.Store(val.Name, curTimeout)
	}

	mux := asynq.NewServeMux()
	l := helper.Logger{
		Ctx:  ctx,
		Name: "job",
	}

	for name, handle := range jobs {
		if handleJob, ok := handle.(job); ok {
			go func(name string, handleJob job) {
				// 注册处理任务处理器
				mux.HandleFunc(name, handleJob.Handle)

				// 获取处理的线程数
				curConcurrency := cfg.Concurrency
				if concurrency, ok := concurrencies[name]; ok {
					curConcurrency = concurrency
				}

				//
				srv := asynq.NewServer(
					opt,
					asynq.Config{
						// Specify how many concurrent workers to use
						Concurrency: curConcurrency,
						Queues: map[string]int{
							name: 10,
						},
						Logger: l, // 日志记录
						RetryDelayFunc: func(n int, e error, t *asynq.Task) time.Duration {
							retryTime, ok := retryTimes[t.Type()]
							if !ok {
								retryTime = cfg.RetryTime
							}

							return retryTime * time.Second
						},
					},
				)

				// 运行处理器
				err = srv.Run(mux)
				if err != nil {
					panic(err)
				}
			}(name, handleJob)
		}
	}

	return nil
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
		Username: cfg.Username,
	}

	for _, val := range cfg.Jobs {
		maxRetries.Store(val.Name, val.MaxRetry)
		timeout.Store(val.Name, val.Timeout)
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
		asynq.Timeout(a.getTimeout(queueName)),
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

func (a *asynqQueue) getTimeout(queueName string) time.Duration {
	to, ok := timeout.Load(queueName)
	if !ok {
		to = cfg.Timeout
	}

	return time.Second * to.(time.Duration)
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
		asynq.Timeout(a.getTimeout(queueName)),
		asynq.Queue(queueName),
		asynq.MaxRetry(a.getMaxRetry(queueName)),
	)

	return err
}

// newAsynq 实例化
func newAsynq() IQueue {
	return &asynqQueue{}
}
