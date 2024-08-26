package category

import (
	"context"
	"fmt"
	"github.com/gogf/gf/v2/errors/gerror"
	"jwz_easy/app/api/internal/helper"
	"jwz_easy/app/api/internal/model"
	"jwz_easy/app/api/internal/model/entity"
	"jwz_easy/app/api/internal/service"
	"slices"

	"jwz_easy/app/api/api/category/v1"
)

func (c *ControllerV1) Category(ctx context.Context, req *v1.CategoryReq) (res *v1.CategoryRes, err error) {

	items, err := helper.Cache[[]v1.Item](ctx, fmt.Sprintf("api:category:%d", req.Sex), func() ([]v1.Item, error) {
		categories, err := service.Category().GetSexCateWithCache(ctx, model.GetCateInput{
			Sex: req.Sex,
		})
		if err != nil {
			return nil, gerror.Cause(err)
		}
		var items []v1.Item

		err = helper.MultiRun[entity.Category](categories, 10, func(index int, t entity.Category) error {
			tagOutput, err := service.Category().GetCategoryTagsWithCache(ctx, model.GetCategoryTagsWithCacheInput{
				Sex:        req.Sex,
				CategoryId: t.Id,
			})
			if err != nil {
				return gerror.Cause(err)
			}
			tags := helper.Iterate[model.CategoryTag, v1.Tag](tagOutput.Tags, func(tag model.CategoryTag) v1.Tag {
				return v1.Tag{
					Id:        tag.Id,
					Name:      tag.Name,
					BookCount: tag.BookCount,
				}
			})
			slices.SortFunc(tags, func(a, b v1.Tag) int {
				return b.BookCount - a.BookCount
			})

			items = append(items, v1.Item{
				Id:        t.Id,
				Name:      t.Name,
				BookCount: tagOutput.BookCount,
				Tags:      tags,
			})

			return nil
		})
		if err != nil {
			return nil, gerror.Cause(err)
		}
		slices.SortFunc(items, func(a, b v1.Item) int {
			return int(a.Id) - int(b.Id)
		})

		return items, nil
	}, 30*60)

	return &v1.CategoryRes{
		Items: items,
	}, gerror.Cause(err)
}
