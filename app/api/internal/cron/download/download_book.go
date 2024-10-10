package download_book

import (
	"encoding/json"
	"github.com/gogf/gf/v2/errors/gerror"
	"golang.org/x/net/context"
	"jwz_easy/app/api/internal/composer/queue"
	"jwz_easy/app/api/internal/cron"
	"jwz_easy/app/api/internal/dao"
	"jwz_easy/app/api/internal/job/push_download_book_job"
	"jwz_easy/app/api/internal/model"
	"jwz_easy/app/api/internal/model/entity"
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
		Fields("id", "title", "download_book_source_id").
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
			defer func() {
				wg.Done()
				<-ch
			}()
			err = q.SendJob(ctx, push_download_book_job.PushDownloadBookJobName, push_download_book_job.PushDownloadBookJobPayload{
				BookId:       book.Id,
				BookSourceId: book.DownloadBookSourceId,
			})
		}(book)
	}

	wg.Wait()

	return err
}

func NewIDownloadBookCron() cron.IHandle {
	return &downloadBookCron{}
}
