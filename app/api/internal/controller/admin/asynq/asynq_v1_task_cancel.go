package asynq

import (
	"context"
	"github.com/gogf/gf/v2/errors/gerror"
	"jwz_easy/app/api/internal/model"
	"jwz_easy/app/api/internal/service"

	"jwz_easy/app/api/admin/asynq/v1"
)

func (c *ControllerV1) TaskCancel(ctx context.Context, req *v1.TaskCancelReq) (res *v1.TaskCancelRes, err error) {
	if req.IsAll {
		err = service.Asynq().TaskCancelAll(ctx, model.TaskInput{
			State: req.State,
			Queue: req.Queue,
		})
	} else if req.TaskId != "" {
		err = service.Asynq().TaskCancel(ctx, model.TaskInput{
			TaskId: req.TaskId,
			Queue:  req.Queue,
		})
	} else if req.TaskIds != nil && len(req.TaskIds) > 0 {
		err = service.Asynq().TaskBatchCancel(ctx, model.TaskBatchInput{
			Queue:   req.Queue,
			State:   req.State,
			TaskIds: req.TaskIds,
		})
	}

	return nil, gerror.Cause(err)
}
