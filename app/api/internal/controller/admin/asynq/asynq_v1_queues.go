package asynq

import (
	"context"
	"jwz_easy/app/api/admin/asynq/v1"
	"jwz_easy/app/api/internal/service"
)

func (c *ControllerV1) Queues(ctx context.Context, req *v1.QueuesReq) (res *v1.QueuesRes, err error) {
	output, err := service.Asynq().Queues(ctx)
	if err != nil {
		return nil, err
	}

	return &v1.QueuesRes{
		Queues: output,
	}, nil
}
