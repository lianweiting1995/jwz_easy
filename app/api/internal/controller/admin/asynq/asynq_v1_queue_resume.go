package asynq

import (
	"context"
	"jwz_easy/app/api/internal/model"
	"jwz_easy/app/api/internal/service"

	"github.com/gogf/gf/v2/errors/gerror"

	"jwz_easy/app/api/admin/asynq/v1"
)

func (c *ControllerV1) QueueResume(ctx context.Context, req *v1.QueueResumeReq) (res *v1.QueueResumeRes, err error) {
	err = service.Asynq().QueueCon(ctx, model.QueueInput{
		Queue: req.Queue,
		Con:   model.QueueResume,
	})

	return nil, gerror.Cause(err)
}
