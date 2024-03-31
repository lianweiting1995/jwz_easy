package book

import (
	"context"

	"jwz_easy/app/api/api/book/v1"
)

func (c *ControllerV1) BookList(ctx context.Context, req *v1.BookListReq) (res *v1.BookListRes, err error) {

	return &v1.BookListRes{
		Msg: "hell",
	}, nil
}
