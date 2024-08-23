package category

import (
	"context"
	"github.com/gogf/gf/v2/errors/gerror"
	"jwz_easy/app/api/internal/helper"
	"jwz_easy/app/api/internal/model/entity"

	"jwz_easy/app/api/internal/model"
	"jwz_easy/app/api/internal/service"

	"jwz_easy/app/api/api/category/v1"
)

func (c *ControllerV1) Category(ctx context.Context, req *v1.CategoryReq) (res *v1.CategoryRes, err error) {
	result, err := service.Category().GetSexCateWithCache(ctx, model.GetCateInput{
		Sex: req.Sex,
	})
	if err != nil {
		return nil, gerror.Cause(err)
	}
	items := helper.Iterate[entity.Category, v1.Item](result, func(category entity.Category) v1.Item {
		return v1.Item{
			Name:      category.Name,
			Id:        category.Id,
			BookCount: int(category.Number),
		}
	})
	items = helper.ObjSortDesc[v1.Item, int](items, func(item v1.Item) int {
		return item.BookCount
	})

	return &v1.CategoryRes{
		Items: items,
	}, nil
}
