package download_book

import (
	"encoding/json"
	"github.com/gogf/gf/v2/errors/gerror"
	"github.com/gogf/gf/v2/frame/g"
	"golang.org/x/net/context"
	"jwz_easy/app/api/internal/composer/queue"
	"jwz_easy/app/api/internal/cron"
	"jwz_easy/app/api/internal/dao"
	"jwz_easy/app/api/internal/job/download_content"
	"jwz_easy/app/api/internal/model"
	"jwz_easy/app/api/internal/model/entity"
	"jwz_easy/app/api/internal/service"
	"slices"
	"sync"
)

type downloadBookCron struct {
	cron.CronParams
}

func (c *downloadBookCron) Exec(ctx context.Context) (err error) {
	var data model.DownloadBookCron
	err = json.Unmarshal([]byte(c.Params), &data)
	if err != nil {
		return gerror.Cause(err)
	}
	// 获取书籍列表
	var books []entity.Book
	err = dao.Book.Ctx(ctx).WhereBetween("id", data.StartId, data.EndId).
		Fields("id", "title", "download_chapters").
		Scan(&books)
	if err != nil {
		return
	}

	wg := sync.WaitGroup{}
	ch := make(chan int, 30)

	q := queue.NewQueue()

	for _, book := range books {
		ch <- 1
		wg.Add(1)
		go func(book entity.Book) {
			var err error
			defer func() {
				wg.Done()
				<-ch
				if err != nil {
					g.Log("download_book").Errorf(ctx, `book 【%d】 handle book failed!! %+v`, book.Id, err)
				}
			}()

			//提取已下载的章节
			var downloadChapters []model.BookChapter
			err = json.Unmarshal([]byte(book.DownloadChapters), &downloadChapters)
			if err != nil {
				return
			}
			var dcList []string
			if downloadChapters != nil {
				for _, val := range downloadChapters {
					dcList = append(dcList, val.Path)
				}
			}
			bookInfo, err := service.Collect().BookInfoWithId(ctx, model.BookDataInput{
				BookId: uint32(book.Id),
			})
			if err != nil {
				return
			}
			for index, bVal := range bookInfo.Chapters {
				chapterRelatePath := service.BookChapter().DownloadBookPath(ctx, model.DownloadBookPath{
					Id:          int(book.Id),
					ChapterName: bVal.Name,
					Index:       index,
					Title:       book.Title,
				})
				if slices.Contains(dcList, chapterRelatePath) {
					continue
				}

				// 判断是否已经下载数据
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
					return
				}
			}
		}(book)

	}

	wg.Wait()

	return nil
}

func NewIDownloadBookCron() cron.IHandle {
	return &downloadBookCron{}
}
