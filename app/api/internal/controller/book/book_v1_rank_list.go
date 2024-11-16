package book

import (
	"context"
	"jwz_easy/app/api/api/book/v1"
	"jwz_easy/app/api/internal/const/sex"
	"jwz_easy/app/api/internal/model"
	"jwz_easy/app/api/internal/service"
)

func (c *ControllerV1) RankList(ctx context.Context, req *v1.RankListReq) (res *v1.RankListRes, err error) {
	result, err := service.Book().RankList(ctx, model.RankInput{
		Type:     "rank:" + req.Type,
		Page:     req.Page,
		PageSize: req.PageSize,
		Sex:      sex.SexEnum(req.Sex),
	})

	var list []v1.BookListDetail
	if err == nil {
		list, err = modelBookListFormat(ctx, result.Books)
	}

	if err != nil {
		return
	}

	return &v1.RankListRes{
		Total: result.Count,
		Items: list,
	}, nil
}
