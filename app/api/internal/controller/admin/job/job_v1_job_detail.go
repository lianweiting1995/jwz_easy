package job

import (
	"context"
	"jwz_easy/app/api/internal/model"
	"jwz_easy/app/api/internal/service"

	"github.com/gogf/gf/v2/errors/gerror"

	"jwz_easy/app/api/admin/job/v1"
)

func (c *ControllerV1) JobDetail(ctx context.Context, req *v1.JobDetailReq) (res *v1.JobDetailRes, err error) {
	result, err := service.Job().Detail(ctx, model.CronDetailInput{
		ID: req.ID,
	})
	if err != nil {
		return nil, gerror.Cause(err)
	}

	return &v1.JobDetailRes{
		ID:      result.Id,
		Name:    result.Name,
		Desc:    result.Desc,
		Params:  result.Params,
		State:   result.State,
		RunTime: result.RunTime,
	}, nil
}
