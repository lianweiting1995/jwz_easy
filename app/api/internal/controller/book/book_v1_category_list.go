package book

import (
	"context"
	"fmt"

	"jwz_easy/app/api/api/book/v1"
	"jwz_easy/app/api/internal/model"
	"jwz_easy/app/api/internal/service"
)

func (c *ControllerV1) CategoryList(ctx context.Context, req *v1.CategoryListReq) (res *v1.CategoryListRes, err error) {
	result, err := service.Category().List(ctx, model.CategoryListInput{})
	fmt.Printf("%+v", result)
	return nil, err
}
