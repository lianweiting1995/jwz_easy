package collect_web

import (
	"context"
	"encoding/json"
	"jwz_easy/app/api/internal/model"
	"jwz_easy/app/api/internal/service"

	"github.com/gogf/gf/v2/errors/gerror"

	"jwz_easy/app/api/admin/collect_web/v1"
)

func (c *ControllerV1) TestContentRule(ctx context.Context, req *v1.TestContentRuleReq) (res *v1.TestContentRuleRes, err error) {
	rule, _ := json.Marshal(req.Rule)
	customRule, _ := json.Marshal(req.CustomRules)
	result, err := service.Collect().GetContent(ctx, model.CollectContentInput{
		Rules:       string(rule),
		CustomRules: string(customRule),
		Url:         req.Uri,
		IsProxy:     req.IsProxy,
		Proxy:       req.Proxy,
	})
	if err != nil {
		return nil, gerror.Cause(err)
	}
	data := string(result)

	return (*v1.TestContentRuleRes)(&data), nil
}
