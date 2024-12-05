package book

import (
	"context"
	v1 "jwz_easy/app/api/admin/book/v1"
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

	directories := []*v1.SourceChapter{}
	var contents []*v1.SourceChapter
	var curChapter *v1.SourceChapter

	for _, chapter := range result.Chapters {
		apiChapter := v1.SourceChapter{
			Chapter:  chapter,
			Children: []v1.SourceChapter{},
		}
		if chapter.Type == model.CollectChapterTypeTitle {
			curChapter = &apiChapter
			directories = append(directories, &apiChapter)
			contents = []*v1.SourceChapter{}
		} else {
			isDown := false
			if chapterTitle, ok := downChapterMap[chapter.Index]; ok && chapterTitle == chapter.Name {
				isDown = true
			}
			apiChapter.IsDownload = isDown
		}
		if curChapter != nil {
			curChapter.Children = append(curChapter.Children, apiChapter)
		} else {
			contents = append(contents, &apiChapter)
		}
	}

	var reChapters []*v1.SourceChapter

	if contents != nil {
		reChapters = contents
	} else {
		reChapters = directories
	}

	return &v1.RequestSourceRes{
		LastUpdate: result.LastUpdate,
		Chapter:    reChapters,
	}, nil
}
