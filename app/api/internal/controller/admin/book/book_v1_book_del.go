package book

import (
	"context"
	"jwz_easy/app/api/admin/book/v1"
	"jwz_easy/app/api/internal/dao"
)

func (c *ControllerV1) BookDel(ctx context.Context, req *v1.BookDelReq) (res *v1.BookDelRes, err error) {
	_, err = dao.Book.Ctx(ctx).Where("id = ?", req.ID).Delete()

	return nil, err
}
