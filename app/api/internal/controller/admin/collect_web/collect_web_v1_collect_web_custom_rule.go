package collect_web

import (
	"context"
	"jwz_easy/app/api/internal/model"

	"jwz_easy/app/api/admin/collect_web/v1"
)

func (c *ControllerV1) CollectWebCustomRule(ctx context.Context, req *v1.CollectWebCustomRuleReq) (res *v1.CollectWebCustomRuleRes, err error) {
	return (*v1.CollectWebCustomRuleRes)(&model.CollectWebCustomRule{}), nil
}
