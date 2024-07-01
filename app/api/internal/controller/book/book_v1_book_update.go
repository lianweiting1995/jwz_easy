package book

import (
	"context"
	"jwz_easy/app/api/internal/global"
	"jwz_easy/app/api/internal/model"
	"jwz_easy/app/api/internal/service"

	"jwz_easy/app/api/api/book/v1"
)

func (c *ControllerV1) BookUpdate(ctx context.Context, req *v1.BookUpdateReq) (res *v1.BookUpdateRes, err error) {
	bookId, err := global.IdConfuse.Decode(req.BookId)
	if err != nil {
		return
	}
	bookSourceId, err := global.IdConfuse.Decode(req.BookSourceId)
	if err != nil {
		return
	}

	err = service.Book().UpdateWithId(ctx, model.BookUpdateInput{
		Id:           bookId,
		BookSourceId: bookSourceId,
	})

	if err != nil {
		return
	}

	return nil, nil
}
