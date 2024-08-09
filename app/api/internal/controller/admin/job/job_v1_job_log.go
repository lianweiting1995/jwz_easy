package job

import (
	"context"

	"github.com/gogf/gf/v2/errors/gcode"
	"github.com/gogf/gf/v2/errors/gerror"

	"jwz_easy/app/api/admin/job/v1"
)

func (c *ControllerV1) JobLog(ctx context.Context, req *v1.JobLogReq) (res *v1.JobLogRes, err error) {
	return nil, gerror.NewCode(gcode.CodeNotImplemented)
}
