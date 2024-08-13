package book

import (
	"context"
	"jwz_easy/app/api/internal/dao"
	"jwz_easy/app/api/internal/model"
	"jwz_easy/app/api/internal/model/do"
	"jwz_easy/app/api/internal/service"

	"github.com/gogf/gf/v2/errors/gcode"
	"github.com/gogf/gf/v2/errors/gerror"

	"jwz_easy/app/api/admin/book/v1"
)

func (c *ControllerV1) RecommendCreate(ctx context.Context, req *v1.RecommendCreateReq) (res *v1.RecommendCreateRes, err error) {
	count, err := dao.BookRecommend.Ctx(ctx).Where("book_id = ?", req.BookId).Count()
	if err != nil {
		return nil, gerror.Cause(err)
	}
	if count > 0 {
		return nil, gerror.New("当前推荐书籍已存在")
	}

	_, err = dao.BookRecommend.Ctx(ctx).Data(do.BookRecommend{
		BookId: req.BookId,
		Weight: req.Weight,
	}).Insert()
	if err != nil {
		return nil, gerror.Cause(err)
	}
	// 重新生成推荐缓存
	_, err = service.Book().CacheRankWithRecommend(ctx, model.CacheRankInput{})

	return nil, gerror.NewCode(gcode.CodeNotImplemented)
}
