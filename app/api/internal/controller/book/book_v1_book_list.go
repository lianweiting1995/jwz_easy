package book

import (
	"context"
	"jwz_easy/app/api/internal/global"
	"strings"

	"github.com/gogf/gf/v2/errors/gcode"
	"github.com/gogf/gf/v2/errors/gerror"

	"jwz_easy/app/api/api/book/v1"
	"jwz_easy/app/api/internal/model"
	"jwz_easy/app/api/internal/service"
)

func (c *ControllerV1) BookList(ctx context.Context, req *v1.BookListReq) (res *v1.BookListRes, err error) {
	var lastId = 0
	if req.LastId != "" {
		lId, err := global.IdConfuse.Decode(req.LastId)
		if err != nil {
			return nil, gerror.NewCode(gcode.CodeOperationFailed, err.Error())
		}
		lastId = int(lId)
	}

	var ids []int
	if req.Ids != "" {
		for _, id := range strings.Split(req.Ids, ",") {
			lId, err := global.IdConfuse.Decode(id)
			if err != nil {
				return nil, gerror.NewCode(gcode.CodeOperationFailed, err.Error())
			}
			ids = append(ids, int(lId))
		}
	}

	result, err := service.Book().List(ctx, model.BookListInput{
		PageSize:   req.PageSize,
		LastId:     lastId,
		Keyword:    req.Keyword,
		CategoryId: req.CategoryId,
		TagId:      req.TagId,
		Page:       req.Page,
		AuthorId:   req.AuthorId,
		FilterType: req.FilterType,
		Ids:        ids,
	})

	var list []v1.BookListDetail
	if err == nil {
		list, err = modelBookListCover(ctx, result.Books)
	}

	if err != nil {
		return nil, gerror.NewCode(gcode.CodeOperationFailed, err.Error())
	}

	return &v1.BookListRes{
		Items: list,
		Total: result.Count,
	}, nil
}
