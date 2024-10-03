package book

import (
	"context"
	"jwz_easy/app/api/internal/dao"
	"jwz_easy/app/api/internal/model/do"

	"github.com/gogf/gf/v2/errors/gerror"

	"jwz_easy/app/api/admin/book/v1"
)

func (c *ControllerV1) BookSourceSave(ctx context.Context, req *v1.BookSourceSaveReq) (res *v1.BookSourceSaveRes, err error) {
	_, err = dao.BookSource.Ctx(ctx).Where("id = ?", req.ID).Update(do.BookSource{
		BookId:    req.BookId,
		Url:       req.Url,
		LastIndex: req.LastIndex,
		Weight:    req.Weight,
	})

	return nil, gerror.Cause(err)
}
