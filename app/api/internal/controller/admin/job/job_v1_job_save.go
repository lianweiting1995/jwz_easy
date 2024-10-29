package job

import (
	"context"
	"jwz_easy/app/api/admin/job/v1"
	"jwz_easy/app/api/internal/model"
	"jwz_easy/app/api/internal/service"
)

func (c *ControllerV1) JobSave(ctx context.Context, req *v1.JobSaveReq) (res *v1.JobSaveRes, err error) {
	params, err := service.Job().GetCronParams(ctx, model.GetCronParamsInput{
		CronType: req.Type,
		Params:   []byte(req.Params),
	})
	if err != nil {
		return nil, err
	}

	_, err = service.Job().UpdateJob(ctx, model.UpdateJobInput{
		Id:      req.ID,
		State:   req.State,
		Type:    req.Type,
		Desc:    req.Desc,
		Runtime: req.RunTime,
		Params:  params,
	})

	return nil, err
}
