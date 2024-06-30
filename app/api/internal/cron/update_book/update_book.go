package update_book

import (
	"database/sql"
	"errors"
	"github.com/gogf/gf/v2/frame/g"
	"golang.org/x/net/context"
	"jwz_easy/app/api/internal/composer/queue"
	"jwz_easy/app/api/internal/const/book"
	"jwz_easy/app/api/internal/cron"
	"jwz_easy/app/api/internal/dao"
	"jwz_easy/app/api/internal/job/update_book"
	"jwz_easy/app/api/internal/model/entity"
	"sync"
)

type UpdateBookCron struct {
}

var runStatus = false

func (u UpdateBookCron) Handle(ctx context.Context) {
	if runStatus {
		return
	}
	runStatus = true
	defer func() {
		runStatus = false
	}()

	var minId uint
	q := queue.NewQueue()
	ch := make(chan int, 50)
	wg := &sync.WaitGroup{}
	num := 0
	for {
		var books []entity.Book
		err := dao.Book.Ctx(ctx).
			Where("last_book_source_id = 0 or is_finsh <> ?", book.FinishEnd).
			Where("id > ?", minId).
			Limit(1000).
			Fields("id").
			Scan(&books)
		if err != nil {
			if errors.Is(err, sql.ErrNoRows) {
				return
			}
			g.Log("cron").Errorf(ctx, "[update_book] get book is failed !! %+v", err)
		}
		if len(books) == 0 {
			return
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
				err := q.SendJob(ctx, update_book.UpdateBookJobName, update_book.UpdateBookPayload{
					BookId: bookVal.Id,
				})
				if err != nil {
					g.Log("cron").Errorf(ctx, "[update_book] book json failed !! %+v", err)
					continue
				}
			}
		}()
		num += len(books)
	}

}

func NewIUpdateBookCron() cron.ICron {
	return &UpdateBookCron{}
}
