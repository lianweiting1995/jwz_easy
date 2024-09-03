package push_download_book_job

import (
	"encoding/json"
	"github.com/gogf/gf/v2/errors/gerror"
	"golang.org/x/net/context"
	"jwz_easy/app/api/internal/composer/queue"
	"jwz_easy/app/api/internal/dao"
	"jwz_easy/app/api/internal/job"
	"jwz_easy/app/api/internal/job/download_content"
	"jwz_easy/app/api/internal/model"
	"jwz_easy/app/api/internal/model/entity"
	"jwz_easy/app/api/internal/service"
	"slices"
)

// PushDownloadBookJobName 投递下载书籍任务
var PushDownloadBookJobName = "job:push_download_book_job"

type PushDownloadBookJobPayload struct {
	BookId       uint `json:"book_id"`
	CollectWebId uint `json:"collect_web_id"`
	BookSourceId int  `json:"book_source_id"` // 下载指定的源
}

type PushDownloadBookJobJob struct {
}

func (p PushDownloadBookJobJob) Exec(ctx context.Context, data []byte) error {
	var payload PushDownloadBookJobPayload
	err := json.Unmarshal(data, &payload)
	if err != nil {
		return gerror.Cause(err)
	}

	var book entity.Book
	err = dao.Book.Ctx(ctx).Where("id = ?", payload.BookId).Scan(&book)
	if err != nil {
		return gerror.Cause(err)
	}

	//提取已下载的章节
	var downloadChapters []model.BookChapter
	err = json.Unmarshal([]byte(book.DownloadChapters), &downloadChapters)
	if err != nil {
		return gerror.Cause(err)
	}
	var dcList []string
	if downloadChapters != nil {
		for _, val := range downloadChapters {
			dcList = append(dcList, val.Path)
		}
	}

	sourceId := book.DownloadBookSourceId
	if payload.BookSourceId != 0 {
		sourceId = payload.BookSourceId
	}

	bookInfo, err := service.Collect().BookInfoWithId(ctx, model.BookDataInput{
		BookId:       uint32(book.Id),
		CollectWebId: uint64(payload.CollectWebId),
		BookSourceId: sourceId,
	})
	if err != nil {
		return gerror.Cause(err)
	}

	// 更新当前的下载源
	if sourceId != bookInfo.SourceId {
		err = service.BookChapter().CleanBookChapterContent(ctx, model.CleanBookChapterContentInput{
			BookId:               payload.BookId,
			NextDownloadSourceId: bookInfo.SourceId,
		})
		if err != nil {
			return gerror.Cause(err)
		}
	}

	q := queue.NewQueue()
	for index, bVal := range bookInfo.Chapters {
		chapterRelatePath := service.BookChapter().DownloadBookPath(ctx, model.DownloadBookPath{
			Id:          int(book.Id),
			ChapterName: bVal.Name,
			Index:       index,
			Title:       book.Title,
		})
		// 判断是否已经下载数据
		if slices.Contains(dcList, chapterRelatePath) {
			continue
		}

		jobParams := download_content.DownloadContentPayload{
			BookId:       int(book.Id),
			Index:        uint(index),
			Url:          bVal.Url,
			BookTitle:    book.Title,
			CollectWebId: int(bookInfo.CollectWeb.Id),
			ChapterName:  bVal.Name,
		}
		err = q.SendJob(ctx, download_content.DownloadContentName, jobParams)
		if err != nil {
			return gerror.Cause(err)
		}
	}

	return nil
}

func NewIPushDownloadBookJobJob() job.IHandle {
	return PushDownloadBookJobJob{}
}
