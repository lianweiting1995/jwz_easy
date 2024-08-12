package job

import (
	"context"
	"jwz_easy/app/api/internal/dao"
	"jwz_easy/app/api/internal/helper"
	"jwz_easy/app/api/internal/model/entity"

	"github.com/gogf/gf/v2/errors/gerror"

	"jwz_easy/app/api/admin/job/v1"
)

func (c *ControllerV1) JobLog(ctx context.Context, req *v1.JobLogReq) (res *v1.JobLogRes, err error) {
	d := dao.JobLog.Ctx(ctx)

	if req.Name != "" {
		d = d.Where("name = ?", req.Name)
	}

	count, err := d.Count()
	if err != nil {
		return nil, gerror.Cause(err)
	}

	var logs []entity.JobLog
	err = d.Page(req.Page, req.PageSize).OrderDesc("id").Scan(&logs)
	if err != nil {
		return nil, gerror.Cause(err)
	}

	return &v1.JobLogRes{
		List: helper.Iterate[entity.JobLog, v1.JobLog](logs, func(log entity.JobLog) v1.JobLog {
			return v1.JobLog{
				ID:     log.Id,
				Name:   log.Name,
				Params: log.Params,
				Status: log.Status,
				Failed: log.Failed,
				ExecAt: log.CreatedAt.String(),
			}
		}),
		Count: count,
	}, nil
}
