package book

import (
	"context"
	"jwz_easy/app/api/admin/book/v1"
	"jwz_easy/app/api/internal/helper"
	"jwz_easy/app/api/internal/model"
)

func (c *ControllerV1) RequestSource(ctx context.Context, req *v1.RequestSourceReq) (res *v1.RequestSourceRes, err error) {
	result, err := getChapters(ctx, req.ID, req.IsForce)
	if err != nil {
		return nil, err
	}

	// 获取下载的章节，是否为已下载
	downChapterMap := helper.Map[model.BookChapter, int, string](result.DownloadChapters, func(item model.BookChapter, result map[int]string) {
		result[item.Index] = item.Title
	})

	return &v1.RequestSourceRes{
		LastUpdate: result.LastUpdate,
		Chapter: helper.Iterate[model.Chapter, v1.SourceChapter](result.Chapters, func(chapter model.Chapter) v1.SourceChapter {
			isDown := false
			if chapterTitle, ok := downChapterMap[int(chapter.Index)]; ok && chapterTitle == chapter.Name {
				isDown = true
			}

			return v1.SourceChapter{
				Chapter:    chapter,
				IsDownload: isDown,
			}
		}),
	}, nil
}
