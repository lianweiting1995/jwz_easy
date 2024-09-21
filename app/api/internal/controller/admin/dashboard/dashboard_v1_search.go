package dashboard

import (
	"context"
	"jwz_easy/app/api/internal/dao"
	"jwz_easy/app/api/internal/helper"
	"jwz_easy/app/api/internal/model/entity"

	"github.com/gogf/gf/v2/errors/gerror"

	"jwz_easy/app/api/admin/dashboard/v1"
)

func (c *ControllerV1) Search(ctx context.Context, req *v1.SearchReq) (res *v1.SearchRes, err error) {
	var history []entity.SearchHistory
	err = dao.SearchHistory.Ctx(ctx).OrderDesc("number").OrderDesc("updated_at").Limit(10).Scan(&history)
	if err != nil {
		return nil, gerror.Cause(err)
	}

	keywords := helper.Iterate[entity.SearchHistory, string](history, func(history entity.SearchHistory) string {
		return history.Keyword
	})

	res = (*v1.SearchRes)(&keywords)

	return
}
