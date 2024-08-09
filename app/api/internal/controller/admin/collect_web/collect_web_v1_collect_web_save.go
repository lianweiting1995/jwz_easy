package collect_web

import (
	"context"
	"github.com/gogf/gf/v2/errors/gerror"
	"jwz_easy/app/api/admin/collect_web/v1"
	"jwz_easy/app/api/internal/dao"
	"jwz_easy/app/api/internal/model"
	"jwz_easy/app/api/internal/model/do"
	"jwz_easy/app/api/internal/model/entity"
	"jwz_easy/app/api/internal/service"
)

func (c *ControllerV1) CollectWebSave(ctx context.Context, req *v1.CollectWebSaveReq) (res *v1.CollectWebSaveRes, err error) {
	var cw entity.CollectWeb
	err = dao.CollectWeb.Ctx(ctx).Where("id = ?", req.ID).Scan(&cw)
	if err != nil {
		return nil, gerror.Cause(err)
	}
	// 判断域名是否存在
	record, err := dao.CollectWeb.Ctx(ctx).Where("id <> ? and domain = ?", req.ID, req.Domain).One()
	if err != nil {
		return nil, gerror.Cause(err)
	}
	if !record.IsEmpty() {
		return nil, gerror.New("站点已存在")
	}

	_, err = dao.CollectWeb.Ctx(ctx).Where("id=?", req.ID).Update(do.CollectWeb{
		Name:        req.Name,
		Domain:      req.Domain,
		Rule:        req.Rule,
		CustomRules: req.CustomRules,
		Status:      req.Status,
		IsUseProxy:  req.IsUseProxy,
		Scheme:      req.Scheme,
		Weight:      req.Weight,
	})
	if err == nil {
		// 清理缓存
		err = service.CollectWeb().CleanCache(ctx, model.CleanCacheInput{
			ID:     uint(req.ID),
			Domain: cw.Domain,
		})
	}

	return nil, gerror.Cause(err)
}
