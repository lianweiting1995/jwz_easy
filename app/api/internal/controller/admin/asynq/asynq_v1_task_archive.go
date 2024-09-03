package asynq

import (
	"context"
	"jwz_easy/app/api/internal/model"
	"jwz_easy/app/api/internal/service"

	"github.com/gogf/gf/v2/errors/gerror"

	"jwz_easy/app/api/admin/asynq/v1"
)

func (c *ControllerV1) TaskArchive(ctx context.Context, req *v1.TaskArchiveReq) (res *v1.TaskArchiveRes, err error) {
	if req.IsAll {
		err = service.Asynq().TaskArchiveAll(ctx, model.TaskInput{
			State: req.State,
			Queue: req.Queue,
		})
	} else if req.TaskId != "" {
		err = service.Asynq().TaskArchive(ctx, model.TaskInput{
			TaskId: req.TaskId,
			Queue:  req.Queue,
		})
	} else if req.TaskIds != nil && len(req.TaskIds) > 0 {
		err = service.Asynq().TaskBatchArchive(ctx, model.TaskBatchInput{
			Queue:   req.Queue,
			State:   req.State,
			TaskIds: req.TaskIds,
		})
	}

	return nil, gerror.Cause(err)
}
