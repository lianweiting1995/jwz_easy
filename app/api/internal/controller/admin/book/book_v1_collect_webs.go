package book

import (
	"context"
	"github.com/gogf/gf/v2/database/gdb"
	"jwz_easy/app/api/internal/dao"
	"jwz_easy/app/api/internal/helper"
	"jwz_easy/app/api/internal/model/entity"
	"time"

	"github.com/gogf/gf/v2/errors/gerror"

	"jwz_easy/app/api/admin/book/v1"
)

func (c *ControllerV1) CollectWebs(ctx context.Context, req *v1.CollectWebsReq) (res *v1.CollectWebsRes, err error) {
	var collectWeb []entity.CollectWeb
	err = dao.CollectWeb.Ctx(ctx).Cache(gdb.CacheOption{
		Name:     "admin:collect_webs",
		Duration: 10 * time.Minute,
		Force:    true,
	}).Fields("id", "name").Scan(&collectWeb)
	if err != nil {
		return nil, gerror.Cause(err)
	}

	result := helper.Iterate[entity.CollectWeb, v1.CollectWeb](collectWeb, func(web entity.CollectWeb) v1.CollectWeb {
		return v1.CollectWeb{
			ID:   web.Id,
			Name: web.Name,
		}
	})
	res = (*v1.CollectWebsRes)(&result)

	return res, nil
}
