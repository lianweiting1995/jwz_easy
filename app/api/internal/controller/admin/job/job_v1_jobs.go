package job

import (
	"context"

	"github.com/gogf/gf/v2/errors/gcode"
	"github.com/gogf/gf/v2/errors/gerror"

	"jwz_easy/app/api/admin/job/v1"
)

func (c *ControllerV1) Jobs(ctx context.Context, req *v1.JobsReq) (res *v1.JobsRes, err error) {
	return nil, gerror.NewCode(gcode.CodeNotImplemented)
}
