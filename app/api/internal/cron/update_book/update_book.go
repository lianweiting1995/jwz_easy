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
	for {
		var books []entity.Book
		err := dao.Book.Ctx(ctx).
			Where("last_book_source_id = 0 or is_finsh <> ?", book.FinishEnd).
			Where("id > ?", minId).
			Fields("id").
			Scan(&books)
		if err != nil {
			if errors.Is(err, sql.ErrNoRows) {
				return
			}
			g.Log("cron").Errorf(ctx, "[update_book] get book is failed !! %+v", err)
		}
		for _, bookVal := range books {
			minId = bookVal.Id
			err := q.SendJob(ctx, update_book.UpdateBookJobName, update_book.UpdateBookPayload{
				BookId: bookVal.Id,
			})
			if err != nil {
				g.Log("cron").Errorf(ctx, "[update_book] book json failed !! %+v", err)
				continue
			}
		}
	}

}

func NewIUpdateBookCron() cron.ICron {
	return &UpdateBookCron{}
}
