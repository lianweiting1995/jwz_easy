package update_book

import (
	"database/sql"
	"errors"
	"fmt"
	"sync"
	"sync/atomic"
	"time"

	"github.com/gogf/gf/v2/frame/g"
	"golang.org/x/net/context"

	"jwz_easy/app/api/internal/composer/queue"
	"jwz_easy/app/api/internal/const/book"
	"jwz_easy/app/api/internal/cron"
	"jwz_easy/app/api/internal/dao"
	"jwz_easy/app/api/internal/job/update_book"
	"jwz_easy/app/api/internal/model/entity"
)

type updateBookCron struct {
	cron.CronParams
}

var runStatus = false

func (u *updateBookCron) Exec(ctx context.Context) (err error) {
	if runStatus {
		return
	}
	runStatus = true
	defer func() {
		runStatus = false
	}()

	var minId uint
	q := queue.NewQueue()
	ch := make(chan int, 3)
	wg := &sync.WaitGroup{}
	num := 0
	var delayTime int64 = 1
	for {
		var books []entity.Book
		err = dao.Book.Ctx(ctx).
			Where("last_book_source_id = 0 or is_finsh <> ?", book.FinishEnd).
			Where("id > ?", minId).
			Limit(100).
			Fields("id").
			Scan(&books)
		if err != nil {
			if errors.Is(err, sql.ErrNoRows) {
				return
			}
			g.Log("cron").Errorf(ctx, "[update_book] get book is failed !! %+v", err)
		}
		if len(books) == 0 {
			break
		}
		minId = books[len(books)-1].Id
		wg.Add(1)
		g.Log("cron").Infof(ctx, "[update book] insert index %d ~ %d", num, num+len(books))
		go func() {
			ch <- 1
			defer func() {
				wg.Done()
				<-ch
			}()
			for _, bookVal := range books {
				d := atomic.LoadInt64(&delayTime)
				fmt.Println(d)
				err := q.SendDelayJob(ctx, update_book.UpdateBookJobName, update_book.UpdateBookPayload{
					BookId: bookVal.Id,
				}, time.Duration(d)*time.Second)
				atomic.AddInt64(&delayTime, 1)
				if err != nil {
					g.Log("cron").Errorf(ctx, "[update_book] id [%d] book queue send failed !! %+v", bookVal.Id, err)
					continue
				}
			}
		}()
		num += len(books)
	}
	wg.Wait()

	return
}

func NewIUpdateBookCron() cron.IHandle {
	return &updateBookCron{}
}
