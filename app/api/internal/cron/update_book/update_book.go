package update_book

import (
	"fmt"
	"github.com/gogf/gf/v2/frame/g"
	"golang.org/x/net/context"
	"jwz_easy/app/api/internal/cron"
	"jwz_easy/app/api/internal/dao"
	"jwz_easy/app/api/internal/model/entity"
	"math"
	"sync"
)

type UpdateBookCron struct {
}

var runStatus = false
var pageSize float64 = 100

func (u UpdateBookCron) Handle(ctx context.Context) {
	if runStatus {
		return
	}
	runStatus = true
	count, err := dao.Book.Ctx(ctx).Count()
	if err != nil {
		g.Log().Errorf(ctx, "count loading failed !! %+v", err)
		return
	}

	var wg sync.WaitGroup
	ch := make(chan int, 30)
	number := int(math.Ceil(float64(count) / pageSize))
	start := 0
	for i := 0; i < number; i++ {

		var books []entity.Book
		err := dao.Book.Ctx(ctx).Where("id > ?", start).
			Fields("collect_book_id").
			Page(i, int(pageSize)).
			Scan(&books)
		if err != nil {
			g.Log().Errorf(ctx, "get book is failed !! %+v", err)
		}
		fmt.Printf("%+v", books)
		for j := 0; j < len(books); j++ {
			wg.Add(1)
			ch <- 1
			go func() {
				defer func() {
					wg.Done()
					<-ch
				}()

			}()
		}

		break
	}

	wg.Wait()
}

func NewIUpdateBookCron() cron.ICron {
	return &UpdateBookCron{}
}
