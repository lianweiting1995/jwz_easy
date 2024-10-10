package book

import (
	"context"
	"github.com/gogf/gf/v2/errors/gerror"
	"jwz_easy/app/api/internal/dao"
	"jwz_easy/app/api/internal/model/entity"
	"jwz_easy/app/api/internal/service"

	"jwz_easy/app/api/admin/book/v1"
)

func (c *ControllerV1) RefreshBook(ctx context.Context, req *v1.RefreshBookReq) (res *v1.RefreshBookRes, err error) {
	var books []entity.Book
	err = dao.Book.Ctx(ctx).WhereIn("id", req.BookId).
		Fields("id", "last_book_source_id").
		Scan(&books)
	if err != nil {
		return nil, gerror.Cause(err)
	}

	err = service.Book().RefreshBookInfoWithQueue(ctx, books)

	return nil, gerror.Cause(err)
}
