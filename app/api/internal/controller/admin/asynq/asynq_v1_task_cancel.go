package asynq

import (
	"context"
	"jwz_easy/app/api/admin/asynq/v1"
	"jwz_easy/app/api/internal/model"
	"jwz_easy/app/api/internal/service"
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

	return nil, err
}
