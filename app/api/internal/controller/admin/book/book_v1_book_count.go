package book

import (
	"context"
	"github.com/gogf/gf/v2/errors/gerror"
	"jwz_easy/app/api/internal/dao"

	"jwz_easy/app/api/admin/book/v1"
)

func (c *ControllerV1) BookCount(ctx context.Context, req *v1.BookCountReq) (res *v1.BookCountRes, err error) {
	d := dao.Book.Ctx(ctx)

	if req.Keyword != "" {
		d = d.WhereLike("title", "%"+req.Keyword+"%")
	}

	count, err := d.Count()
	if err != nil {
		return nil, gerror.Cause(err)
	}

	return &v1.BookCountRes{
		Count: count,
	}, nil
}
