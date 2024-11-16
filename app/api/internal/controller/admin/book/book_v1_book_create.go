package book

import (
	"context"
	"jwz_easy/app/api/admin/book/v1"
)

func (c *ControllerV1) BookCreate(ctx context.Context, req *v1.BookCreateReq) (res *v1.BookCreateRes, err error) {
	con := &bookCon{
		BookMeta: req.BookMeta,
	}
	err = con.InitConData(ctx)
	if err != nil {
		return
	}
	err = con.HandleData(ctx)

	return
}
