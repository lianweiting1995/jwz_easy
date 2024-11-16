package book

import (
	"context"
	"jwz_easy/app/api/internal/model"
	"jwz_easy/app/api/internal/service"

	"jwz_easy/app/api/api/book/v1"
)

func (c *ControllerV1) UpdateBookList(ctx context.Context, req *v1.UpdateBookListReq) (res *v1.UpdateBookListRes, err error) {
	result, err := service.Book().List(ctx, model.BookListInput{
		PageSize:     req.Limit,
		LastUpdateAt: req.LastUpdateAt,
		Type:         "update",
		Sex:          req.Sex,
	})

	var list []v1.BookListDetail
	if err == nil {
		list, err = modelBookListFormat(ctx, result.Books)
	}

	if err != nil {
		return
	}

	return &v1.UpdateBookListRes{
		Items: list,
		Total: result.Count,
	}, nil
}
