package job

import (
	"context"
	"github.com/hibiken/asynq"
)

type Job interface {
	Handle(context.Context, *asynq.Task) error
}
