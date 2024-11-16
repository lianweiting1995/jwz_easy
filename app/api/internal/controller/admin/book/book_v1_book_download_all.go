package book

import (
	"context"
	"jwz_easy/app/api/admin/book/v1"
	"jwz_easy/app/api/internal/dao"
	"jwz_easy/app/api/internal/model/entity"
	"jwz_easy/app/api/internal/service"
)

func (c *ControllerV1) BookDownloadAll(ctx context.Context, req *v1.BookDownloadAllReq) (res *v1.BookDownloadAllRes, err error) {
	var books []entity.Book
	err = dao.Book.Ctx(ctx).WhereIn("id", req.BookIds).
		Fields("id", "download_book_source_id").
		Scan(&books)
	if err != nil {
		err = err
		return
	}
	err = service.Book().DownloadBookChapterWithQueue(ctx, books)

	return nil, err
}
