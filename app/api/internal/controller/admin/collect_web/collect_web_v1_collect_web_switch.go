package collect_web

import (
	"context"
	"github.com/gogf/gf/v2/errors/gerror"
	"jwz_easy/app/api/internal/dao"

	"jwz_easy/app/api/admin/collect_web/v1"
)

func (c *ControllerV1) CollectWebSwitch(ctx context.Context, req *v1.CollectWebSwitchReq) (res *v1.CollectWebSwitchRes, err error) {
	_, err = dao.CollectWeb.Ctx(ctx).Where("id = ?", req.ID).Data(map[string]any{
		req.Field: req.Value,
	}).Update()

	return nil, gerror.Cause(err)
}
