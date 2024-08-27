package asynq

import (
	"context"
	"github.com/gogf/gf/v2/errors/gerror"
	"jwz_easy/app/api/internal/model"
	"jwz_easy/app/api/internal/service"

	"jwz_easy/app/api/admin/asynq/v1"
)

func (c *ControllerV1) QueueDel(ctx context.Context, req *v1.QueueDelReq) (res *v1.QueueDelRes, err error) {
	err = service.Asynq().QueueCon(ctx, model.QueueInput{
		Queue: req.Queue,
		Con:   model.QueueDel,
	})

	return nil, gerror.Cause(err)
}
