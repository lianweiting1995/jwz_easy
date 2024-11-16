package asynq

import (
	"context"
	"jwz_easy/app/api/admin/asynq/v1"
	"jwz_easy/app/api/internal/model"
	"jwz_easy/app/api/internal/service"
)

func (c *ControllerV1) QueueResume(ctx context.Context, req *v1.QueueResumeReq) (res *v1.QueueResumeRes, err error) {
	err = service.Asynq().QueueCon(ctx, model.QueueInput{
		Queue: req.Queue,
		Con:   model.QueueResume,
	})

	return nil, err
}
