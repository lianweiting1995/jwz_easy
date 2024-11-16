package book

import (
	"context"
	"jwz_easy/app/api/admin/book/v1"
	"jwz_easy/app/api/internal/dao"
)

func (c *ControllerV1) BookSourceDel(ctx context.Context, req *v1.BookSourceDelReq) (res *v1.BookSourceDelRes, err error) {
	_, err = dao.BookSource.Ctx(ctx).Where("id = ?", req.ID).Delete()
	return nil, err
}
