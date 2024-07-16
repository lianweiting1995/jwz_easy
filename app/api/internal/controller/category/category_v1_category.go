package category

import (
	"context"

	"jwz_easy/app/api/internal/model"
	"jwz_easy/app/api/internal/service"

	"jwz_easy/app/api/api/category/v1"
)

func (c *ControllerV1) Category(ctx context.Context, req *v1.CategoryReq) (res *v1.CategoryRes, err error) {
	result, err := service.Category().List(ctx, model.CategoryListInput{})
	if err != nil {
		return
	}
	var items []v1.Item
	for _, val := range result {
		for _, child := range val.Children {
			items = append(items, v1.Item{
				Id: child.ID,
				//Icon: child.Icon,
				Name: child.Name,
			})
		}
	}
	return &v1.CategoryRes{
		Items: items,
	}, nil
}
