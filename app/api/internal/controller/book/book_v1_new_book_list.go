package book

import (
	"context"

	"github.com/gogf/gf/v2/errors/gcode"
	"github.com/gogf/gf/v2/errors/gerror"

	"jwz_easy/app/api/api/book/v1"
	"jwz_easy/app/api/internal/model"
	"jwz_easy/app/api/internal/service"
)

func (c *ControllerV1) NewBookList(ctx context.Context, req *v1.NewBookListReq) (res *v1.NewBookListRes, err error) {
	result, err := service.Book().List(ctx, model.BookListInput{
		PageSize: req.PageSize,
		LastId:   req.LastId,
		Page:     req.Page,
		Type:     "new",
	})

	var list []v1.BookListDetail
	if err == nil {
		list, err = modelBookListCover(ctx, result.Books)
	}

	if err != nil {
		return nil, gerror.NewCode(gcode.CodeOperationFailed, err.Error())
	}

	return &v1.NewBookListRes{
		Items: list,
		Total: result.Count,
	}, nil
}
