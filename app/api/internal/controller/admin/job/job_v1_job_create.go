package job

import (
	"context"
	"jwz_easy/app/api/internal/model"
	"jwz_easy/app/api/internal/service"

	"github.com/gogf/gf/v2/errors/gerror"

	"jwz_easy/app/api/admin/job/v1"
)

func (c *ControllerV1) JobCreate(ctx context.Context, req *v1.JobCreateReq) (res *v1.JobCreateRes, err error) {
	params, err := service.Job().GetCronParams(ctx, model.GetCronParamsInput{
		CronType: req.Type,
		Params:   []byte(req.Params),
	})
	if err != nil {
		return nil, gerror.Cause(err)
	}

	err = service.Job().CreateJob(ctx, model.CreateJobInput{
		Name:    req.Name,
		State:   req.State,
		Type:    req.Type,
		Desc:    req.Desc,
		Runtime: req.RunTime,
		Params:  params,
	})

	return nil, gerror.Cause(err)
}
