package book

import (
	"context"
	"database/sql"
	"errors"
	"github.com/gogf/gf/v2/errors/gerror"
	"jwz_easy/app/api/internal/dao"
	"jwz_easy/app/api/internal/model/do"
	"jwz_easy/app/api/internal/model/entity"

	"jwz_easy/app/api/admin/book/v1"
)

func (c *ControllerV1) BookSourceCreate(ctx context.Context, req *v1.BookSourceCreateReq) (res *v1.BookSourceCreateRes, err error) {
	var source entity.BookSource
	// 判断当前站点是否已存在
	err = dao.BookSource.Ctx(ctx).Where("book_id = ? and collect_web_id = ?", req.BookId, req.CollectWebId).
		Fields("id").Scan(&source)
	if err != nil && !errors.Is(err, sql.ErrNoRows) {
		return nil, gerror.Cause(err)
	}
	if source.Id != 0 {
		return nil, gerror.New("当前站点已存在")
	}

	_, err = dao.BookSource.Ctx(ctx).Insert(do.BookSource{
		BookId:       req.BookId,
		CollectWebId: req.CollectWebId,
		Url:          req.Url,
		LastIndex:    req.LastIndex,
		Weight:       req.Weight,
	})

	return nil, gerror.Cause(err)
}
