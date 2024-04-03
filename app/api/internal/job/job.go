package job

import (
	"context"

	"github.com/hibiken/asynq"
)

type Job interface {
	Handle(ctx context.Context, t *asynq.Task) error
}

var Jobs = map[string]Job{
	DemoJobName: NewIDemoJob(),
}
