package dashboard

import (
	"context"

	"github.com/gogf/gf/v2/errors/gcode"
	"github.com/gogf/gf/v2/errors/gerror"

	"jwz_easy/app/api/admin/dashboard/v1"
)

func (c *ControllerV1) Dashboard(ctx context.Context, req *v1.DashboardReq) (res *v1.DashboardRes, err error) {

	return nil, gerror.NewCode(gcode.CodeNotImplemented)
}
