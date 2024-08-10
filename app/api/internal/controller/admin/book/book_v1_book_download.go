package book

import (
	"context"
	"encoding/json"
	"github.com/gogf/gf/v2/errors/gerror"
	"jwz_easy/app/api/admin/book/v1"
	"jwz_easy/app/api/internal/dao"
	"jwz_easy/app/api/internal/helper"
	"jwz_easy/app/api/internal/model"
	"jwz_easy/app/api/internal/model/entity"
	"slices"
)

func (c *ControllerV1) BookDownload(ctx context.Context, req *v1.BookDownloadReq) (res *v1.BookDownloadRes, err error) {
	var book entity.Book
	err = dao.Book.Ctx(ctx).Where("id = ?", req.BookId).Scan(&book)
	if err != nil {
		return nil, gerror.Cause(err)
	}
	var chapters []model.BookChapter
	err = json.Unmarshal([]byte(book.DownloadChapters), &chapters)
	if err != nil {
		return nil, gerror.Cause(err)
	}
	// 数据排序
	slices.SortFunc(chapters, func(a, b model.BookChapter) int {
		return a.Index - b.Index
	})

	return &v1.BookDownloadRes{
		Chapters: helper.Iterate[model.BookChapter, v1.Chapter](chapters, func(chapter model.BookChapter) v1.Chapter {
			return v1.Chapter{
				Name:  chapter.Title,
				Path:  chapter.Path,
				Index: chapter.Index,
			}
		}),
	}, nil
}
