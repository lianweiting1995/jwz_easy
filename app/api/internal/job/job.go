package job

import (
	"context"
	"github.com/hibiken/asynq"
)

type IHandle interface {
	Exec(context.Context, []byte) error
}

type IJob interface {
	Handle(context.Context, *asynq.Task) error
	SetHandle(handle IHandle) IJob
}

type Job struct {
	handle IHandle
}

func (j *Job) Handle(ctx context.Context, task *asynq.Task) error {
	return j.handle.Exec(ctx, task.Payload())
}

func (j *Job) SetHandle(handle IHandle) IJob {
	j.handle = handle
	return j
}

func NewIJob() IJob {
	return &Job{}
}
