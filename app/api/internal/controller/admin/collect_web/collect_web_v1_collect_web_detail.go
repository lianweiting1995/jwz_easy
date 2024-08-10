package collect_web

import (
	"context"

	"github.com/gogf/gf/v2/errors/gcode"
	"github.com/gogf/gf/v2/errors/gerror"

	"jwz_easy/app/api/admin/collect_web/v1"
)

func (c *ControllerV1) CollectWebDetail(ctx context.Context, req *v1.CollectWebDetailReq) (res *v1.CollectWebDetailRes, err error) {
	return nil, gerror.NewCode(gcode.CodeNotImplemented)
}
