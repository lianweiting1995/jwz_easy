package job

import (
	"context"
	"jwz_easy/app/api/internal/model"
	"jwz_easy/app/api/internal/service"

	"github.com/gogf/gf/v2/errors/gerror"

	"jwz_easy/app/api/admin/job/v1"
)

func (c *ControllerV1) JobPush(ctx context.Context, req *v1.JobPushReq) (res *v1.JobPushRes, err error) {
	params, err := service.Job().GetCronParams(ctx, model.GetCronParamsInput{
		CronType: req.Type,
		Params:   []byte(req.Params),
	})

	err = service.Job().PushJob(ctx, model.PushJobInput{
		Type:   req.Type,
		Params: params,
		Name:   req.Name,
	})

	return nil, gerror.Cause(err)
}
