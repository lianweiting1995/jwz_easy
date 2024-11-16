package book

import (
	"context"
	"encoding/json"
	"jwz_easy/app/api/admin/book/v1"
	"jwz_easy/app/api/internal/dao"
	"jwz_easy/app/api/internal/model/do"
	"jwz_easy/app/api/internal/service"
)

func (c *ControllerV1) UpdateBookSourceChapters(ctx context.Context, req *v1.UpdateBookSourceChaptersReq) (res *v1.UpdateBookSourceChaptersRes, err error) {
	chapters := service.BookSource().UniqueChapter(ctx, req.Chapter)
	data, err := json.Marshal(&chapters)
	if err == nil {
		_, err = dao.BookSource.Ctx(ctx).Where("id = ?", req.ID).Update(do.BookSource{
			Chapters: string(data),
		})
	}

	return nil, err
}
