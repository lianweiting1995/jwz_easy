package job

import (
	"context"

	"github.com/hibiken/asynq"
)

type Job interface {
	Handle(context.Context, *asynq.Task) error
}

var Jobs = map[string]any{
	DemoJobName:     NewIDemoJob(),
	RobotJobName:    NewIRobotJob(),
	CollectBookName: NewICollectBookJob(),
}
