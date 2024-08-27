package asynq

import (
	"context"
	"jwz_easy/app/api/internal/service"

	"github.com/gogf/gf/v2/errors/gerror"
	"jwz_easy/app/api/admin/asynq/v1"
)

func (c *ControllerV1) Queues(ctx context.Context, req *v1.QueuesReq) (res *v1.QueuesRes, err error) {
	output, err := service.Asynq().Queues(ctx)
	if err != nil {
		return nil, gerror.Cause(err)
	}

	return &v1.QueuesRes{
		Queues: output,
	}, nil
}
