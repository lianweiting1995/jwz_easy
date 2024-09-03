package asynq

import (
	"context"
	"github.com/hibiken/asynq"
	"jwz_easy/app/api/internal/helper"
	"jwz_easy/app/api/internal/model"
	"jwz_easy/app/api/internal/service"

	"github.com/gogf/gf/v2/errors/gerror"

	"jwz_easy/app/api/admin/asynq/v1"
)

func (c *ControllerV1) TaskList(ctx context.Context, req *v1.TaskListReq) (res *v1.TaskListRes, err error) {
	output, err := service.Asynq().TaskList(ctx, model.TaskListInput{
		Page:     req.Page,
		PageSize: req.PageSize,
		State:    req.State,
		Queue:    req.Queue,
	})
	if err != nil {
		return nil, gerror.Cause(err)
	}

	infoOutput, err := service.Asynq().QueueInfo(ctx, model.QueueInput{
		Queue: req.Queue,
	})
	if err != nil {
		return nil, gerror.Cause(err)
	}

	return &v1.TaskListRes{
		Tasks: helper.Iterate[*asynq.TaskInfo, v1.Task](output.Tasks, func(info *asynq.TaskInfo) v1.Task {
			return v1.Task{
				ID:            info.ID,
				Payload:       string(info.Payload),
				Type:          info.Type,
				State:         info.State,
				MaxRetry:      info.MaxRetry,
				Retried:       info.Retried,
				LastErr:       info.LastErr,
				LastFailedAt:  info.LastFailedAt,
				Timeout:       info.Timeout,
				Deadline:      info.Deadline,
				NextProcessAt: info.NextProcessAt,
				Retention:     info.Retention,
				CompletedAt:   info.CompletedAt,
				Result:        string(info.Result),
			}
		}),
		Stats: infoOutput.Current,
	}, nil
}
