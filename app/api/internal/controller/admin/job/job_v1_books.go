package job

import (
	"context"
	"database/sql"
	"errors"
	"fmt"

	v1 "jwz_easy/app/api/admin/job/v1"
	"jwz_easy/app/api/internal/dao"
	"jwz_easy/app/api/internal/helper"
	"jwz_easy/app/api/internal/model/entity"
	"jwz_easy/app/api/internal/service"
)

func (c *ControllerV1) Books(ctx context.Context, req *v1.BooksReq) (res *v1.BooksRes, err error) {
	var book []entity.Book
	d := dao.Book.Ctx(ctx).Limit(50).OrderDesc("id").Fields("id", "title", "cover", "cover_path")
	if req.Ids != nil {
		d = d.WhereIn("id", req.Ids)
	}
	if req.Keyword != "" {
		d = d.WhereLike("title", fmt.Sprintf("%%%s%%", req.Keyword))
	}
	err = d.Scan(&book)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, nil
	}
	result := helper.Iterate[entity.Book, v1.Book](book, func(b entity.Book) v1.Book {
		cover := service.Book().GetCover(ctx, b)
		return v1.Book{
			Cover: cover,
			ID:    b.Id,
			Title: b.Title,
		}
	})

	return (*v1.BooksRes)(&result), nil
}
