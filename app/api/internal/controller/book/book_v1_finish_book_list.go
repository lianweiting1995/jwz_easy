package book

import (
	"context"

	"jwz_easy/app/api/api/book/v1"
	"jwz_easy/app/api/internal/model"
	"jwz_easy/app/api/internal/service"
)

func (c *ControllerV1) FinishBookList(ctx context.Context, req *v1.FinishBookListReq) (res *v1.FinishBookListRes, err error) {
	result, err := service.Book().List(ctx, model.BookListInput{
		PageSize: req.PageSize,
		LastId:   req.LastId,
		Page:     req.Page,
		Type:     "finish",
	})

	var list []v1.BookListDetail
	if err == nil {
		list, err = modelBookListCover(ctx, result.Books)
	}

	if err != nil {
		return
	}

	return &v1.FinishBookListRes{
		Items: list,
		Total: result.Count,
	}, nil
}
