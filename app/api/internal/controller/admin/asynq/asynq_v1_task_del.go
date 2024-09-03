package asynq

import (
	"context"
	"jwz_easy/app/api/internal/model"
	"jwz_easy/app/api/internal/service"

	"github.com/gogf/gf/v2/errors/gerror"

	"jwz_easy/app/api/admin/asynq/v1"
)

func (c *ControllerV1) TaskDel(ctx context.Context, req *v1.TaskDelReq) (res *v1.TaskDelRes, err error) {
	if req.IsAll {
		err = service.Asynq().TaskDeleteAll(ctx, model.TaskInput{
			State: req.State,
			Queue: req.Queue,
		})
	} else if req.TaskId != "" {
		err = service.Asynq().TaskDelete(ctx, model.TaskInput{
			TaskId: req.TaskId,
			Queue:  req.Queue,
		})
	} else if req.TaskIds != nil && len(req.TaskIds) > 0 {
		err = service.Asynq().TaskBatchDelete(ctx, model.TaskBatchInput{
			Queue:   req.Queue,
			State:   req.State,
			TaskIds: req.TaskIds,
		})
	}

	return nil, gerror.Cause(err)
}
