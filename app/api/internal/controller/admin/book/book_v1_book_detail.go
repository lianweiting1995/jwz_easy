package book

import (
	"context"
	"jwz_easy/app/api/internal/dao"
	"jwz_easy/app/api/internal/helper"
	"jwz_easy/app/api/internal/model/entity"

	"github.com/gogf/gf/v2/errors/gerror"

	"jwz_easy/app/api/admin/book/v1"
)

func (c *ControllerV1) BookDetail(ctx context.Context, req *v1.BookDetailReq) (res *v1.BookDetailRes, err error) {
	var books []entity.Book
	err = dao.Book.Ctx(ctx).Where("id = ?", req.ID).Scan(&books)
	if err != nil {
		return nil, gerror.Cause(err)
	}

	list := helper.Iterate[entity.Book, *v1.Book](books, func(book entity.Book) *v1.Book {
		b := formatBook(ctx, bookDetail{Book: book})
		return &b
	})

	// 获取作者信息
	err = getAuthors(ctx, books, list)
	if err != nil {
		return nil, gerror.Cause(err)
	}

	// 获取分类信息
	err = getCategory(ctx, books, list)
	if err != nil {
		return nil, gerror.Cause(err)
	}

	// 获取标签信息
	err = getTags(ctx, books, list)
	if err != nil {
		return nil, gerror.Cause(err)
	}

	err = getSources(ctx, books, list)

	if err != nil {
		return nil, gerror.Cause(err)
	}

	bookRes := list[0]

	return (*v1.BookDetailRes)(bookRes), nil
}
