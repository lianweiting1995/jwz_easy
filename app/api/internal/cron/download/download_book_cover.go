package download_book

import (
	"context"
	"encoding/json"
	"github.com/gogf/gf/v2/frame/g"
	"jwz_easy/app/api/internal/cron"
	"jwz_easy/app/api/internal/dao"
	"jwz_easy/app/api/internal/model"
	"jwz_easy/app/api/internal/model/entity"
	"jwz_easy/app/api/internal/service"
	"sync"
)

type downloadBookCoverCron struct {
	cron.CronParams
}

func (c *downloadBookCoverCron) Exec(ctx context.Context) (err error) {
	var data model.DownloadBookCoverCron
	err = json.Unmarshal([]byte(c.Params), &data)
	if err != nil {
		return
	}

	var books []entity.Book
	err = dao.Book.Ctx(ctx).
		Where("cover <> '' and cover_path=''").
		WhereBetween("id", data.StartId, data.EndId).
		Fields("id", "cover").
		Scan(&books)
	if err != nil {
		return
	}

	ch := make(chan int, 100)
	wg := sync.WaitGroup{}

	for _, book := range books {
		ch <- 1
		wg.Add(1)
		go func(book entity.Book, ch *chan int, wg *sync.WaitGroup) {
			defer func() {
				wg.Done()
				<-*ch
			}()

			err = service.Book().DownloadBookCoverWithQueue(ctx, model.DownloadCoverInput{
				BookId: book.Id,
				Cover:  book.Cover,
			})

			if err != nil {
				g.Log("cron").Errorf(ctx, "[download book cover] book [%d] send job failed!!%+v", book.Id, err)
			}
		}(book, &ch, &wg)
	}

	wg.Wait()

	return nil
}

func NewIDownloadBookCoverCron() cron.IHandle {
	return &downloadBookCoverCron{}
}
