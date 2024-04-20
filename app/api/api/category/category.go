// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package category

import (
	"context"

	"jwz_easy/app/api/api/category/v1"
)

type ICategoryV1 interface {
	Category(ctx context.Context, req *v1.CategoryReq) (res *v1.CategoryRes, err error)
}
