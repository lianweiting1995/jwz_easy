package job

import (
	"context"
	"jwz_easy/app/api/internal/dao"
	"jwz_easy/app/api/internal/helper"
	"jwz_easy/app/api/internal/model/entity"

	"github.com/gogf/gf/v2/errors/gerror"

	"jwz_easy/app/api/admin/job/v1"
)

func (c *ControllerV1) Jobs(ctx context.Context, req *v1.JobsReq) (res *v1.JobsRes, err error) {
	d := dao.Job.Ctx(ctx)
	if req.Type != 0 {
		d = d.Where("type = ?", req.Type)
	}
	count, err := d.Count()
	if err != nil {
		return nil, gerror.Cause(err)
	}
	if count == 0 {
		return &v1.JobsRes{
			Total: count,
		}, nil
	}

	var jobs []entity.Job
	err = d.Page(req.Page, req.PageSize).OrderDesc("id").Scan(&jobs)
	if err != nil {
		return nil, gerror.Cause(err)
	}

	return &v1.JobsRes{
		List: helper.Iterate[entity.Job, v1.Job](jobs, func(job entity.Job) v1.Job {
			return v1.Job{
				ID:        job.Id,
				Name:      job.Name,
				Desc:      job.Desc,
				Type:      job.Type,
				Params:    job.Params,
				State:     job.State,
				RunTime:   job.RunTime,
				CreatedAt: job.CreatedAt.String(),
				UpdatedAt: job.UpdatedAt.String(),
			}
		}),
		Total: count,
	}, nil
}
