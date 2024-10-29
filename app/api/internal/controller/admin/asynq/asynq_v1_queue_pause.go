package asynq

import (
	"context"
	"jwz_easy/app/api/internal/model"
	"jwz_easy/app/api/internal/service"

	"jwz_easy/app/api/admin/asynq/v1"
)

func (c *ControllerV1) QueuePause(ctx context.Context, req *v1.QueuePauseReq) (res *v1.QueuePauseRes, err error) {
	err = service.Asynq().QueueCon(ctx, model.QueueInput{
		Queue: req.Queue,
		Con:   model.QueuePause,
	})

	return nil, err
}
