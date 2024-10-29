package book

import (
	"context"
	"jwz_easy/app/api/admin/book/v1"
	"jwz_easy/app/api/internal/dao"
	"jwz_easy/app/api/internal/model/entity"
	"jwz_easy/app/api/internal/service"
)

func (c *ControllerV1) RefreshBook(ctx context.Context, req *v1.RefreshBookReq) (res *v1.RefreshBookRes, err error) {
	var books []entity.Book
	err = dao.Book.Ctx(ctx).WhereIn("id", req.BookId).
		Fields("id", "last_book_source_id").
		Scan(&books)
	if err != nil {
		return nil, err
	}

	err = service.Book().RefreshBookInfoWithQueue(ctx, books)

	return nil, err
}
