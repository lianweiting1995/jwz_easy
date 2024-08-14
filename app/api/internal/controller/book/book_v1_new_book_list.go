package book

import (
	"context"

	"jwz_easy/app/api/api/book/v1"
	"jwz_easy/app/api/internal/model"
	"jwz_easy/app/api/internal/service"
)

func (c *ControllerV1) NewBookList(ctx context.Context, req *v1.NewBookListReq) (res *v1.NewBookListRes, err error) {
	result, err := service.Book().List(ctx, model.BookListInput{
		PageSize: req.Limit,
		AddAt:    req.AddAt,
		Type:     "new",
		Sex:      req.Sex,
	})

	var list []v1.BookListDetail
	if err == nil {
		list, err = modelBookListFormat(ctx, result.Books)
	}

	if err != nil {
		return
	}

	return &v1.NewBookListRes{
		Items: list,
		Total: result.Count,
	}, nil
}
