package book

import (
	"context"

	"jwz_easy/app/api/api/book/v1"
	"jwz_easy/app/api/internal/model"
	"jwz_easy/app/api/internal/service"
)

func (c *ControllerV1) RecommendBookList(ctx context.Context, req *v1.RecommendBookListReq) (res *v1.RecommendBookListRes, err error) {
	result, err := service.Book().List(ctx, model.BookListInput{
		PageSize: req.PageSize,
		LastId:   req.LastId,
		Page:     req.Page,
		Type:     "recommend",
	})

	var list []v1.BookListDetail
	if err == nil {
		list, err = modelBookListCover(ctx, result.Books)
	}

	if err != nil {
		return
	}

	return &v1.RecommendBookListRes{
		Items: list,
		Total: result.Count,
	}, nil
}
