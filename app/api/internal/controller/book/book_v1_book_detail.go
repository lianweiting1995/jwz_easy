package book

import (
	"context"

	"jwz_easy/app/api/api/book/v1"
)

func (c *ControllerV1) BookDetail(ctx context.Context, req *v1.BookDetailReq) (res *v1.BookDetailRes, err error) {

	return &v1.BookDetailRes{
		ID: req.ID,
	}, nil
}
