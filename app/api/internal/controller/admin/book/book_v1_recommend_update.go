package book

import (
	"context"
	"github.com/gogf/gf/v2/errors/gerror"
	"jwz_easy/app/api/internal/dao"
	"jwz_easy/app/api/internal/model"
	"jwz_easy/app/api/internal/model/do"
	"jwz_easy/app/api/internal/service"

	"jwz_easy/app/api/admin/book/v1"
)

func (c *ControllerV1) RecommendUpdate(ctx context.Context, req *v1.RecommendUpdateReq) (res *v1.RecommendUpdateRes, err error) {
	count, err := dao.BookRecommend.Ctx(ctx).
		Where("id <> ?", req.ID).
		Where("book_id = ?", req.BookId).
		Count()
	if err != nil {
		return nil, gerror.Cause(err)
	} else if count > 0 {
		return nil, gerror.New("当前书籍已在其他推荐位上")
	}
	_, err = dao.BookRecommend.Ctx(ctx).Where("id = ?", req.ID).Update(do.BookRecommend{
		BookId: req.BookId,
		Weight: req.Weight,
	})
	if err != nil {
		return nil, gerror.Cause(err)
	}
	_, err = service.Book().CacheRankWithRecommend(ctx, model.CacheRankInput{})

	return nil, gerror.Cause(err)
}
