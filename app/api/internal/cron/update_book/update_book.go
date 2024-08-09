package update_book

import (
	"encoding/json"
	"jwz_easy/app/api/internal/const/book"
	"jwz_easy/app/api/internal/dao"
	"sync"
	"time"

	"github.com/gogf/gf/v2/frame/g"
	"golang.org/x/net/context"

	"jwz_easy/app/api/internal/composer/queue"
	"jwz_easy/app/api/internal/cron"
	"jwz_easy/app/api/internal/helper"
	"jwz_easy/app/api/internal/job/update_book"
	"jwz_easy/app/api/internal/model"
	"jwz_easy/app/api/internal/model/entity"
)

type updateBookCron struct {
	cron.CronParams
}

func (u *updateBookCron) Exec(ctx context.Context) (err error) {
	var data model.UpdateBookCron
	err = json.Unmarshal([]byte(u.Params), &data)
	if err != nil {
		return
	}

	q := queue.NewQueue()
	ch := make(chan int, 3)
	wg := &sync.WaitGroup{}

	// 检索是否完结
	var books []entity.Book
	if data.Ids != nil {
		err = dao.Book.Ctx(ctx).
			Where("(cover = '' and last_chapter_name = '') or is_finish <> ?", book.FinishEnd).
			Where("last_update_at <= ?", time.Now().Add(-24*time.Hour).Format(time.DateTime)).
			WhereIn("id", data.Ids).
			Fields("id").
			Scan(&books)
	} else {
		err = dao.Book.Ctx(ctx).
			Where("(cover = '' and last_chapter_name = '') or is_finish <> ?", book.FinishEnd).
			Where("last_update_at <= ?", time.Now().Add(-24*time.Hour).Format(time.DateTime)).
			WhereBetween("id", data.StartId, data.EndId).
			Fields("id").
			Scan(&books)
	}
	if err != nil {
		return
	}

	for _, val := range books {
		ch <- 1
		wg.Add(1)
		go func(book entity.Book) {
			defer func() {
				wg.Done()
				<-ch
			}()
			second := time.Duration(helper.RandNumber(1, 3600))
			err = q.SendDelayJob(context.Background(), update_book.UpdateBookJobName, update_book.UpdateBookPayload{
				BookId: book.Id,
			}, second*time.Second)
			if err != nil {
				g.Log("cron").Errorf(ctx, "[update book] book [%d] push failed!!%+v", book.Id, err)
				return
			}
		}(val)
	}

	wg.Wait()

	return
}

func NewIUpdateBookCron() cron.IHandle {
	return &updateBookCron{}
}
