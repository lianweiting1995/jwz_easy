// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package book

import (
	"context"

	"jwz_easy/app/api/api/book/v1"
)

type IBookV1 interface {
	Ad(ctx context.Context, req *v1.AdReq) (res *v1.AdRes, err error)
	BookList(ctx context.Context, req *v1.BookListReq) (res *v1.BookListRes, err error)
	BookDetail(ctx context.Context, req *v1.BookDetailReq) (res *v1.BookDetailRes, err error)
	CategoryList(ctx context.Context, req *v1.CategoryListReq) (res *v1.CategoryListRes, err error)
}
