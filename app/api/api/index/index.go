// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package index

import (
	"context"

	"jwz_easy/app/api/api/index/v1"
)

type IIndexV1 interface {
	BookList(ctx context.Context, req *v1.BookListReq) (res *v1.BookListRes, err error)
}
