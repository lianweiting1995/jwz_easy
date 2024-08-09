package collect_web

import (
	"context"
	"jwz_easy/app/api/internal/dao"
	"jwz_easy/app/api/internal/model"
	"jwz_easy/app/api/internal/model/entity"
	"jwz_easy/app/api/internal/service"

	"github.com/gogf/gf/v2/errors/gerror"

	"jwz_easy/app/api/admin/collect_web/v1"
)

func (c *ControllerV1) CollectWebDel(ctx context.Context, req *v1.CollectWebDelReq) (res *v1.CollectWebDelRes, err error) {
	var cw entity.CollectWeb
	err = dao.CollectWeb.Ctx(ctx).Where("id = ?", req.ID).Scan(&cw)
	if err != nil {
		return nil, gerror.Cause(err)
	}
	_, err = dao.CollectWeb.Ctx(ctx).Where("id = ?", req.ID).Delete()
	if err == nil {
		// 清理缓存
		err = service.CollectWeb().CleanCache(ctx, model.CleanCacheInput{
			ID:     uint(req.ID),
			Domain: cw.Domain,
		})
	}

	return nil, gerror.Cause(err)
}
