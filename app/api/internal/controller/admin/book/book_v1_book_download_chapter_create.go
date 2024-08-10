package book

import (
	"context"
	"jwz_easy/app/api/internal/dao"
	"jwz_easy/app/api/internal/model"
	"jwz_easy/app/api/internal/model/entity"
	"jwz_easy/app/api/internal/service"

	"github.com/gogf/gf/v2/errors/gerror"

	"jwz_easy/app/api/admin/book/v1"
)

func (c *ControllerV1) BookDownloadChapterCreate(ctx context.Context, req *v1.BookDownloadChapterCreateReq) (res *v1.BookDownloadChapterCreateRes, err error) {
	var book entity.Book
	err = dao.Book.Ctx(ctx).Where("id = ?", req.BookId).
		Fields("id", "title").
		Scan(&book)
	if err != nil {
		return nil, gerror.Cause(err)
	}
	_, err = service.BookChapter().CreateBookChapterContent(ctx, model.CreateBookChapterContentInput{
		Data:        []byte(req.Content),
		Id:          req.BookId,
		Title:       book.Title,
		ChapterName: req.ChapterName,
		Index:       req.Index,
	})

	return nil, gerror.Cause(err)
}
