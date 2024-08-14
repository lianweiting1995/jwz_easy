package book

import (
	"context"
	"github.com/gogf/gf/v2/database/gdb"
	"jwz_easy/app/api/internal/dao"
	"jwz_easy/app/api/internal/helper"
	"jwz_easy/app/api/internal/model/entity"
	"time"

	"github.com/gogf/gf/v2/errors/gerror"

	"jwz_easy/app/api/admin/book/v1"
)

func (c *ControllerV1) Categories(ctx context.Context, req *v1.CategoriesReq) (res *v1.CategoriesRes, err error) {
	var categories []entity.Category
	err = dao.Category.Ctx(ctx).Cache(gdb.CacheOption{
		Name:     "admin:categories",
		Duration: 10 * time.Minute,
		Force:    true,
	}).Scan(&categories)
	if err != nil {
		return nil, gerror.Cause(err)
	}

	result := helper.Iterate[entity.Category, v1.Category](categories, func(category entity.Category) v1.Category {
		return v1.Category{
			ID:   category.Id,
			Name: category.Name,
		}
	})

	return (*v1.CategoriesRes)(&result), nil
}
