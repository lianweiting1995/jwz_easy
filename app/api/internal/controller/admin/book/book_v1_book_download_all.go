package book

import (
	"context"
	"jwz_easy/app/api/internal/dao"
	"jwz_easy/app/api/internal/model/entity"
	"jwz_easy/app/api/internal/service"

	"github.com/gogf/gf/v2/errors/gerror"

	"jwz_easy/app/api/admin/book/v1"
)

func (c *ControllerV1) BookDownloadAll(ctx context.Context, req *v1.BookDownloadAllReq) (res *v1.BookDownloadAllRes, err error) {
	var books []entity.Book
	err = dao.Book.Ctx(ctx).WhereIn("id", req.BookIds).
		Fields("id", "download_book_source_id").
		Scan(&books)
	if err != nil {
		err = gerror.Cause(err)
		return
	}
	err = service.Book().DownloadBookChapterWithQueue(ctx, books)

	return nil, gerror.Cause(err)
}
