package book

import (
	"context"

	"github.com/gogf/gf/v2/errors/gcode"
	"github.com/gogf/gf/v2/errors/gerror"

	"jwz_easy/app/api/api/book/v1"
	"jwz_easy/app/api/internal/model"
	"jwz_easy/app/api/internal/service"
)

func (c *ControllerV1) BookList(ctx context.Context, req *v1.BookListReq) (res *v1.BookListRes, err error) {
	result, err := service.Book().List(ctx, model.BookListInput{
		PageSize:   req.PageSize,
		LastId:     req.LastId,
		Keyword:    req.Keyword,
		CategoryId: req.CategoryId,
		TagId:      req.TagId,
		Page:       req.Page,
	})
	if err != nil {
		return nil, gerror.NewCode(gcode.CodeOperationFailed, err.Error())
	}
	var items []v1.BookListDetail
	for _, val := range result.Books {
		var (
			tags       []v1.BookTag
			categories []v1.BookCategory
		)

		if val.Tags != nil {
			for _, val := range val.Tags {
				tags = append(tags, v1.BookTag{
					ID:   val.Id,
					Name: val.Name,
				})
			}
		}

		if val.Cates != nil {
			for _, val := range val.Cates {
				categories = append(categories, v1.BookCategory{
					ID:   val.ID,
					Name: val.Name,
				})
			}
		}

		items = append(items, v1.BookListDetail{
			ID:     val.Id,
			Title:  val.Title,
			Desc:   val.Description,
			Icon:   val.Cover,
			Author: val.Author,
			Tags:   tags,
			Cates:  categories,
		})
	}

	return &v1.BookListRes{
		Items: items,
		Total: result.Count,
	}, nil
}
