package book

import (
	"context"
	"github.com/gogf/gf/v2/errors/gerror"
	"jwz_easy/app/api/internal/dao"
	"jwz_easy/app/api/internal/model"
	"jwz_easy/app/api/internal/service"

	"jwz_easy/app/api/admin/book/v1"
)

func (c *ControllerV1) RecommendDel(ctx context.Context, req *v1.RecommendDelReq) (res *v1.RecommendDelRes, err error) {
	record, err := dao.BookRecommend.Ctx(ctx).WhereIn("id", req.IDs).Delete()

	if err != nil {
		return nil, gerror.Cause(err)
	}
	r, err := record.RowsAffected()
	if err == nil && r > 0 {
		_, err = service.Book().CacheRankWithRecommend(ctx, model.CacheRankInput{})
	}

	return nil, gerror.Cause(err)
}
