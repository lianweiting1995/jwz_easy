package book

import (
	"context"
	"jwz_easy/app/api/internal/dao"

	"jwz_easy/app/api/admin/book/v1"
)

func (c *ControllerV1) BookFieldUpdate(ctx context.Context, req *v1.BookFieldUpdateReq) (res *v1.BookFieldUpdateRes, err error) {
	_, err = dao.Book.Ctx(ctx).WhereIn("id", req.BookId).Update(map[string]int{
		req.Field: req.Value,
	})

	return nil, err
}
