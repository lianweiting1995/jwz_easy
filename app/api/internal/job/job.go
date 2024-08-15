package job

import (
	"context"
	"github.com/gogf/gf/v2/errors/gerror"
	"github.com/gogf/gf/v2/frame/g"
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
	err := j.handle.Exec(ctx, task.Payload())
	if err != nil {
		g.Log("job").Errorf(ctx, "【%s】 %s handle failed!\n%+v", task.Type(), string(task.Payload()), err)
	}

	return gerror.Cause(err)
}

func (j *Job) SetHandle(handle IHandle) IJob {
	j.handle = handle
	return j
}

func NewIJob() IJob {
	return &Job{}
}
