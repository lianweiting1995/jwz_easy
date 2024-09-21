package collect_web

import (
	"context"
	"github.com/gogf/gf/v2/errors/gerror"
	"jwz_easy/app/api/admin/collect_web/v1"
	"jwz_easy/app/api/internal/dao"
)

func (c *ControllerV1) CollectWebSwitch(ctx context.Context, req *v1.CollectWebSwitchReq) (res *v1.CollectWebSwitchRes, err error) {
	var value any
	if req.Field == "scheme" {
		value = "http"
		if req.Value == 1 {
			value = "https"
		}
	} else {
		value = req.Value
	}

	_, err = dao.CollectWeb.Ctx(ctx).Where("id = ?", req.ID).Data(map[string]any{
		req.Field: value,
	}).Update()

	return nil, gerror.Cause(err)
}
