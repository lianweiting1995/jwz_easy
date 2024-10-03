package book

import (
	"context"
	"jwz_easy/app/api/internal/dao"

	"github.com/gogf/gf/v2/errors/gerror"

	"jwz_easy/app/api/admin/book/v1"
)

func (c *ControllerV1) BookSourceDel(ctx context.Context, req *v1.BookSourceDelReq) (res *v1.BookSourceDelRes, err error) {
	_, err = dao.BookSource.Ctx(ctx).Where("id = ?", req.ID).Delete()
	return nil, gerror.Cause(err)
}
