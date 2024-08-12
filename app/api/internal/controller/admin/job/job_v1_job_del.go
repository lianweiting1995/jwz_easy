package job

import (
	"context"
	"github.com/gogf/gf/v2/errors/gerror"
	"jwz_easy/app/api/admin/job/v1"
	"jwz_easy/app/api/internal/model"
	"jwz_easy/app/api/internal/service"
)

func (c *ControllerV1) JobDel(ctx context.Context, req *v1.JobDelReq) (res *v1.JobDelRes, err error) {
	err = service.Job().Delete(ctx, model.CronDelInput{
		ID: req.ID,
	})

	return nil, gerror.Cause(err)
}
