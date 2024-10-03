package book

import (
	"context"
	"encoding/json"
	"jwz_easy/app/api/internal/composer/queue"
	"jwz_easy/app/api/internal/dao"
	"jwz_easy/app/api/internal/helper"
	"jwz_easy/app/api/internal/job/download_content"
	"jwz_easy/app/api/internal/model"
	"jwz_easy/app/api/internal/model/do"
	"jwz_easy/app/api/internal/model/entity"
	"jwz_easy/app/api/internal/service"
	"time"

	"github.com/gogf/gf/v2/errors/gerror"

	"jwz_easy/app/api/admin/book/v1"
)

func (c *ControllerV1) DownloadChapter(ctx context.Context, req *v1.DownloadChapterReq) (res *v1.DownloadChapterRes, err error) {
	var book entity.Book
	// 获取书籍信息
	err = dao.Book.Ctx(ctx).Where("id = ?", req.BookId).
		Fields("id", "title", "download_book_source_id").
		Scan(&book)
	if err != nil {
		return nil, gerror.Cause(err)
	}
	// 获取章节
	collectWebId, _, chapters, err := getChapters(ctx, req.SourceId, 0)
	if err != nil {
		return nil, gerror.Cause(err)
	}
	if len(chapters) == 0 {
		return nil, gerror.New("章节为空")
	}
	firstChapter := chapters[0]
	// 预处理，请求一章判断，是否规则正确
	payload, err := json.Marshal(download_content.DownloadContentPayload{
		BookId:       req.BookId,
		Index:        firstChapter.Index,
		Url:          firstChapter.Url,
		BookTitle:    book.Title,
		CollectWebId: int(collectWebId),
	})
	if err != nil {
		return nil, gerror.Cause(err)
	}
	err = download_content.NewIDownloadContentJob().Exec(ctx, payload)
	if err != nil {
		return nil, gerror.Cause(err)
	}
	// 判断之前下载的源是否一致
	if book.DownloadBookSourceId != req.SourceId {
		_, err = dao.Book.Ctx(ctx).Where("id = ?", req.BookId).Update(do.Book{
			DownloadBookSourceId: req.SourceId,
			DownloadChapters:     "[]",
		})
		if err != nil {
			err = gerror.Cause(err)
			return
		}
	}
	// 没有异常，开始投递数据
	q := queue.NewQueue()
	err = helper.MultiRun[model.Chapter](chapters, 20, func(index int, t model.Chapter) error {
		return q.SendJob(ctx, download_content.DownloadContentName, download_content.DownloadContentPayload{
			BookId:       req.BookId,
			Index:        t.Index,
			Url:          t.Url,
			BookTitle:    book.Title,
			ChapterName:  t.Name,
			CollectWebId: int(collectWebId),
		})
	})

	return nil, gerror.Cause(err)
}

func getChapters(ctx context.Context, sourceId int, isForce int) (collectWebId uint, lastUpdate string, chapters []model.Chapter, err error) {
	sourceResult, err := service.Book().ChaptersSource(ctx, model.BookChapterSourceIntput{
		BookSourceId: sourceId,
	})
	if err != nil {
		err = gerror.Cause(err)
		return
	}
	lastUpdate = sourceResult.LastUpdate.String()
	collectWebId = sourceResult.CollectWebId

	// 是否进行请求
	isRequest := true

	// 格式化章节数据
	chapters = sourceResult.Chapters
	if isForce == 1 {
		isRequest = true
	} else if len(chapters) > 0 && (sourceResult.IsFinish || time.Now().Sub(sourceResult.LastCollect) < time.Hour*24) {
		isRequest = false
	}
	if isRequest {
		var requestUrl string
		requestUrl, err = service.CollectWeb().FormatRequestUrl(ctx, model.FormatRequestInput{
			Url:          sourceResult.Url,
			CollectWebId: int(sourceResult.CollectWebId),
		})
		if err != nil {
			err = gerror.Cause(err)
			return
		}
		var contentResult *model.AnalysisBookOutput
		contentResult, err = service.Collect().AnalysisBookData(ctx, model.AnalysisBookInput{
			Url:           requestUrl,
			Rules:         sourceResult.Rule,
			CustomRules:   sourceResult.CustomRule,
			IsProxy:       sourceResult.IsProxy,
			LastPageIndex: sourceResult.LastPageIndex,
		})
		if err != nil {
			err = gerror.Cause(err)
			return
		}

		chapters = service.BookSource().UniqueChapter(ctx, chapters, contentResult.Chapters...)

		// 触发书籍数据更新
		err = service.BookSource().UpdateWithId(ctx, model.BookSourceUpdateWithIdInput{
			Id:            sourceId,
			LastCollectAt: time.Now(),
			Chapter:       chapters,
			LastPageIndex: contentResult.LastPageIndex,
			LastUrl:       contentResult.LastRequestUri,
			LastUpdateAt:  contentResult.LastUpdate,
		})
		if err != nil {
			err = gerror.Cause(err)
			return
		}
	}
	return
}
