package book

import (
	"context"
	"encoding/json"
	v1 "jwz_easy/app/api/admin/book/v1"
	"jwz_easy/app/api/internal/composer/queue"
	"jwz_easy/app/api/internal/const/collect_web"
	"jwz_easy/app/api/internal/dao"
	"jwz_easy/app/api/internal/helper"
	"jwz_easy/app/api/internal/job/download_content"
	"jwz_easy/app/api/internal/model"
	"jwz_easy/app/api/internal/model/do"
	"jwz_easy/app/api/internal/model/entity"
	"jwz_easy/app/api/internal/service"
	"time"

	"github.com/gogf/gf/v2/errors/gerror"
	"github.com/gogf/gf/v2/frame/g"
)

func (c *ControllerV1) DownloadChapter(ctx context.Context, req *v1.DownloadChapterReq) (res *v1.DownloadChapterRes, err error) {
	var book entity.Book
	// 获取书籍信息
	err = dao.Book.Ctx(ctx).Where("id = ?", req.BookId).
		Fields("id", "title", "download_book_source_id", "download_chapters").
		Scan(&book)
	if err != nil {
		return nil, err
	}

	var (
		collectWebId uint
		chapters     []model.Chapter
	)
	if len(req.Chapters) > 0 && req.SourceId != 0 {
		var source entity.BookSource
		err = dao.BookSource.Ctx(ctx).Where("id = ?", req.SourceId).
			Fields("collect_web_id").
			Scan(&source)
		if err != nil {
			return nil, err
		}
		chapters = req.Chapters
		collectWebId = source.CollectWebId
	} else {
		// 获取章节
		result, err := getChapters(ctx, req.SourceId, 0)
		if err != nil {
			return nil, err
		}
		collectWebId = result.CollectWebId
		chapters = result.Chapters
	}

	err = syncDownChapter(ctx, downChapter{
		BookId:       req.BookId,
		BookTitle:    book.Title,
		Chapters:     chapters,
		CollectWebId: int(collectWebId),
		Book:         book,
		SourceId:     req.SourceId,
	})

	return nil, err
}

type getChaptersResult struct {
	CollectWebId     uint
	LastUpdate       string
	Chapters         []model.Chapter
	DownloadChapters []model.BookChapter
}

func getChapters(ctx context.Context, sourceId int, isForce int) (*getChaptersResult, error) {
	sourceResult, err := service.Book().ChaptersSource(ctx, model.BookChapterSourceIntput{
		BookSourceId: sourceId,
	})
	if err != nil {
		return nil, err
	}
	result := getChaptersResult{}

	// 检索下载的章节数据
	if sourceId == sourceResult.Book.DownloadBookSourceId {
		err = json.Unmarshal([]byte(sourceResult.Book.DownloadChapters), &result.DownloadChapters)
		if err != nil {
			return nil, err
		}
	}

	result.LastUpdate = sourceResult.LastUpdate.String()
	result.CollectWebId = sourceResult.CollectWebId

	// 是否进行请求
	isRequest := true

	// 格式化已有的章节数据
	result.Chapters = sourceResult.Chapters
	if isForce == 1 {
		isRequest = true
	} else if len(result.Chapters) > 0 && (sourceResult.IsFinish || time.Now().Sub(sourceResult.LastCollect) < time.Hour*24) {
		isRequest = false
	}
	if isRequest {
		var requestUrl string
		requestUrl, err = service.CollectWeb().FormatRequestUrl(ctx, model.FormatRequestInput{
			Url:          sourceResult.Url,
			CollectWebId: int(sourceResult.CollectWebId),
		})
		if err != nil {
			return nil, err
		}
		var contentResult *model.AnalysisBookOutput
		contentResult, err = service.Collect().AnalysisBookData(ctx, model.AnalysisBookInput{
			Url:           requestUrl,
			DescUrl:       sourceResult.DescUrl,
			ChapterUrl:    sourceResult.Url,
			CollectType:   sourceResult.CollectType,
			Rules:         sourceResult.Rule,
			CustomRules:   sourceResult.CustomRule,
			IsProxy:       sourceResult.IsProxy,
			LastPageIndex: sourceResult.LastPageIndex,
			Proxy:         g.Cfg().MustGet(ctx, "proxy.url").String(),
		})
		if err != nil {
			return nil, err
		}

		result.Chapters = service.BookSource().UniqueChapter(ctx, result.Chapters, contentResult.Chapters...)

		// 触发书籍数据更新
		err = service.BookSource().UpdateWithId(ctx, model.BookSourceUpdateWithIdInput{
			Id:            sourceId,
			LastCollectAt: time.Now(),
			Chapter:       result.Chapters,
			LastPageIndex: contentResult.LastPageIndex,
			LastUrl:       contentResult.LastRequestUri,
			LastUpdateAt:  contentResult.LastUpdate,
		})
		if err != nil {
			return nil, err
		}
	}

	return &result, nil
}

type downChapter struct {
	BookId       int
	BookTitle    string
	Chapters     []model.Chapter
	CollectWebId int
	Book         entity.Book
	SourceId     int
}

// syncDownChapter 异步下载章节
func syncDownChapter(ctx context.Context, downMeta downChapter) error {
	if len(downMeta.Chapters) == 0 {
		return gerror.New("章节为空")
	}
	firstChapter := downMeta.Chapters[0]
	// 预处理，请求一章判断，是否规则正确
	var cw entity.CollectWeb
	err := service.CollectWeb().FirstCache(ctx, downMeta.CollectWebId, &cw)
	if err != nil {
		return err
	}

	// 获取章节内容
	_, err = service.Collect().GetContent(ctx, model.CollectContentInput{
		BookName:    downMeta.BookTitle,
		Rules:       cw.Rule,
		CustomRules: cw.CustomRules,
		IsProxy:     cw.IsUseProxy == collect_web.IsUseProxyTrue,
		Index:       uint(firstChapter.Index),
		Url:         firstChapter.Url,
		ChapterName: firstChapter.Name,
	})
	if err != nil {
		return err
	}
	// 判断之前下载的源是否一致
	if downMeta.Book.DownloadBookSourceId != downMeta.SourceId {
		_, err = dao.Book.Ctx(ctx).Where("id = ?", downMeta.BookId).Update(do.Book{
			DownloadBookSourceId: downMeta.SourceId,
			DownloadChapters:     "[]",
		})
		if err != nil {
			return err
		}
	} else {
		var bookChapters []model.BookChapter
		err = json.Unmarshal([]byte(downMeta.Book.DownloadChapters), &bookChapters)
		if err != nil {
			return err
		}
		// 判断其中是否已存在下载的数据，存在则移除
		if len(bookChapters) > 0 {
			waitChapters := helper.Map(downMeta.Chapters, func(item model.Chapter, result map[int]string) {
				result[item.Index] = item.Name
			})
			updateChapter := helper.Filter[model.BookChapter, model.BookChapter](bookChapters, func(index int, t model.BookChapter) bool {
				title, ok := waitChapters[t.Index]

				return !(ok && title == t.Title)
			}, func(index int, t model.BookChapter) model.BookChapter {
				return t
			})
			updateChapterStr := "[]"
			if updateChapter != nil {
				updateData, err := json.Marshal(updateChapter)
				if err != nil {
					return nil
				}
				updateChapterStr = string(updateData)
			}
			_, err = dao.Book.Ctx(ctx).Where("id = ?", downMeta.BookId).Update(do.Book{
				DownloadBookSourceId: downMeta.SourceId,
				DownloadChapters:     updateChapterStr,
			})
		}
	}
	// 没有异常，开始投递数据
	q := queue.NewQueue()
	return helper.MultiRun[model.Chapter](downMeta.Chapters, 20, func(index int, t model.Chapter) error {
		return q.SendJob(ctx, download_content.DownloadContentName, download_content.DownloadContentPayload{
			BookId:       downMeta.BookId,
			Index:        uint(t.Index),
			Url:          t.Url,
			BookTitle:    downMeta.BookTitle,
			ChapterName:  t.Name,
			CollectWebId: downMeta.CollectWebId,
		})
	})
}
