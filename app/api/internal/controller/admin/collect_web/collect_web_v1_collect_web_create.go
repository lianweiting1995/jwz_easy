package collect_web

import (
	"context"
	"jwz_easy/app/api/internal/dao"
	"jwz_easy/app/api/internal/model/do"

	"github.com/gogf/gf/v2/errors/gerror"

	v1 "jwz_easy/app/api/admin/collect_web/v1"
)

func (c *ControllerV1) CollectWebCreate(ctx context.Context, req *v1.CollectWebCreateReq) (res *v1.CollectWebCreateRes, err error) {
	record, err := dao.CollectWeb.Ctx(ctx).Where("domain = ?", req.Domain).Fields("id").One()
	if err != nil {
		return nil, err
	}
	if !record.IsEmpty() {
		return nil, gerror.New("站点已存在")
	}

	_, err = dao.CollectWeb.Ctx(ctx).Insert(do.CollectWeb{
		Name:        req.Name,
		Domain:      req.Domain,
		Rule:        req.Rule,
		CustomRules: req.CustomRules,
		Status:      req.Status,
		IsUseProxy:  req.IsUseProxy,
		Scheme:      req.Scheme,
		Weight:      req.Weight,
		CollectType: req.CollectType,
	})

	return nil, err
}
