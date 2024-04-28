// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package book

import (
	"context"

	"jwz_easy/app/api/api/book/v1"
)

type IBookV1 interface {
	BookList(ctx context.Context, req *v1.BookListReq) (res *v1.BookListRes, err error)
	BookDetail(ctx context.Context, req *v1.BookDetailReq) (res *v1.BookDetailRes, err error)
	Content(ctx context.Context, req *v1.ContentReq) (res *v1.ContentRes, err error)
	ContentSave(ctx context.Context, req *v1.ContentSaveReq) (res *v1.ContentSaveRes, err error)
	Directory(ctx context.Context, req *v1.DirectoryReq) (res *v1.DirectoryRes, err error)
}
