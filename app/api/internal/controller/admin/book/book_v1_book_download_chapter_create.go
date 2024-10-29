package book

import (
	"context"
	"jwz_easy/app/api/admin/book/v1"
	"jwz_easy/app/api/internal/dao"
	"jwz_easy/app/api/internal/model"
	"jwz_easy/app/api/internal/model/entity"
	"jwz_easy/app/api/internal/service"
)

func (c *ControllerV1) BookDownloadChapterCreate(ctx context.Context, req *v1.BookDownloadChapterCreateReq) (res *v1.BookDownloadChapterCreateRes, err error) {
	var book entity.Book
	err = dao.Book.Ctx(ctx).Where("id = ?", req.BookId).
		Fields("id", "title").
		Scan(&book)
	if err != nil {
		return nil, err
	}
	_, err = service.BookChapter().CreateBookChapterContent(ctx, model.CreateBookChapterContentInput{
		Data:        []byte(req.Content),
		Id:          req.BookId,
		Title:       book.Title,
		ChapterName: req.ChapterName,
		Index:       req.Index,
	})

	return nil, err
}
