package job

import (
	"context"

	"github.com/gogf/gf/v2/errors/gcode"
	"github.com/gogf/gf/v2/errors/gerror"

	"jwz_easy/app/api/admin/job/v1"
)

func (c *ControllerV1) JobUpdate(ctx context.Context, req *v1.JobUpdateReq) (res *v1.JobUpdateRes, err error) {
	return nil, gerror.NewCode(gcode.CodeNotImplemented)
}
