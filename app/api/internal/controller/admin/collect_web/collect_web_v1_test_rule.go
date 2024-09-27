package collect_web

import (
	"context"
	"jwz_easy/app/api/internal/model"
	"jwz_easy/app/api/internal/service"

	"github.com/gogf/gf/v2/errors/gerror"

	"jwz_easy/app/api/admin/collect_web/v1"
)

func (c *ControllerV1) TestRule(ctx context.Context, req *v1.TestRuleReq) (res *v1.TestRuleRes, err error) {
	result, err := service.Collect().AnalysisBookData(ctx, model.AnalysisBookInput{
		Rules:         req.Rule,
		CustomRules:   req.CustomRules,
		IsProxy:       req.IsProxy,
		Url:           req.Uri,
		LastPageIndex: 0,
		Proxy:         req.Proxy,
	})

	if err != nil {
		return nil, gerror.Cause(err)
	}

	return &v1.TestRuleRes{
		Chapters:      result.Chapters,
		LastPageIndex: result.LastPageIndex,
		Content:       string(result.Content),
		LastUpdate:    result.LastUpdate,
		Cover:         result.Cover,
		Title:         result.Title,
		Category:      result.Category,
		Author:        result.Author,
		Desc:          result.Desc,
	}, nil
}
