package collect_web

import (
	"context"
	"encoding/json"
	"github.com/gogf/gf/v2/errors/gerror"
	"jwz_easy/app/api/internal/dao"
	"jwz_easy/app/api/internal/helper"
	"jwz_easy/app/api/internal/model/entity"

	"jwz_easy/app/api/admin/collect_web/v1"
)

func (c *ControllerV1) CollectWeb(ctx context.Context, req *v1.CollectWebReq) (res *v1.CollectWebRes, err error) {
	var collectWebs []entity.CollectWeb
	d := dao.CollectWeb.Ctx(ctx)
	if req.Keyword != "" {
		d = d.WhereLike("name", "%"+req.Keyword+"%")
	}
	err = d.Page(req.Page, req.PageSize).OrderDesc("id").Scan(&collectWebs)
	if err != nil {
		return nil, gerror.Cause(err)
	}

	count, err := d.Count()
	if err != nil {
		return nil, gerror.Cause(err)
	}

	return &v1.CollectWebRes{
		List: helper.Iterate[entity.CollectWeb, v1.CollectWeb](collectWebs, func(web entity.CollectWeb) v1.CollectWeb {
			var (
				rule       v1.Rule
				customRule v1.CustomRule
			)
			_ = json.Unmarshal([]byte(web.Rule), &rule)
			_ = json.Unmarshal([]byte(web.CustomRules), &customRule)

			return v1.CollectWeb{
				Id:          web.Id,
				Name:        web.Name,
				Domain:      web.Domain,
				Rule:        rule,
				CustomRules: customRule,
				Status:      web.Status,
				IsUseProxy:  web.IsUseProxy,
				Scheme:      web.Scheme,
				Weight:      web.Weight,
				CreatedAt:   web.CreatedAt.String(),
				UpdatedAt:   web.UpdatedAt.String(),
			}
		}),
		Count: count,
	}, nil
}
