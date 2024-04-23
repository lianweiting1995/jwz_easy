package category

import (
	"context"

	"github.com/gogf/gf/v2/errors/gcode"
	"github.com/gogf/gf/v2/errors/gerror"

	"jwz_easy/app/api/internal/model"
	"jwz_easy/app/api/internal/service"

	"jwz_easy/app/api/api/category/v1"
)

func (c *ControllerV1) Category(ctx context.Context, req *v1.CategoryReq) (res *v1.CategoryRes, err error) {
	result, err := service.Category().List(ctx, model.CategoryListInput{})
	if err != nil {
		return nil, gerror.NewCode(gcode.CodeOperationFailed, err.Error())
	}
	var pItems []v1.Item
	for _, val := range result {
		var items []v1.ItemChild
		for _, child := range val.Children {
			items = append(items, v1.ItemChild{
				Id:     child.ID,
				Icon:   child.Icon,
				Name:   child.Name,
				Number: child.Number,
			})
		}
		pItems = append(pItems, v1.Item{
			Id:       val.ID,
			Name:     val.Name,
			Icon:     val.Icon,
			Number:   val.Number,
			Children: items,
		})
	}
	return &v1.CategoryRes{
		Items: pItems,
	}, nil
}
