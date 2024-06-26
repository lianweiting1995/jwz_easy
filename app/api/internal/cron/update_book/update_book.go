package update_book

import (
	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/os/gtime"
	"golang.org/x/net/context"
	"jwz_easy/app/api/internal/const/book"
	"jwz_easy/app/api/internal/cron"
	"jwz_easy/app/api/internal/dao"
	"jwz_easy/app/api/internal/model"
	"jwz_easy/app/api/internal/model/do"
	"jwz_easy/app/api/internal/model/entity"
	"jwz_easy/app/api/internal/service"
	"math"
	"sync"
	"time"
)

type UpdateBookCron struct {
}

var runStatus = false
var pageSize float64 = 7

func (u UpdateBookCron) Handle(ctx context.Context) {
	if runStatus {
		return
	}
	runStatus = true
	count, err := dao.Book.Ctx(ctx).Where("is_finsh <> ?", book.FinishEnd).Count()
	if err != nil {
		g.Log().Errorf(ctx, "count loading failed !! %+v", err)
		return
	}

	var wg sync.WaitGroup
	ch := make(chan int, 30)
	number := int(math.Ceil(float64(count) / pageSize))
	beginId := 0
	for i := 0; i < number; i++ {
		var books []entity.Book
		err := dao.Book.Ctx(ctx).Where("id > ?", beginId).
			Fields("id").
			Page(i, int(pageSize)).
			Scan(&books)
		if err != nil {
			g.Log().Errorf(ctx, "get book is failed !! %+v", err)
		}
		for _, bookVal := range books {
			wg.Add(1)
			ch <- 1
			go func() {
				defer func() {
					wg.Done()
					<-ch
				}()
				result, err := service.Collect().BookInfoWithId(ctx, model.BookDataInput{
					BookId: uint32(bookVal.Id),
				})
				if err != nil {
					g.Log().Errorf(ctx, "[update book failed] book_id [%d]! %+v", bookVal.Id, err)
					return
				}
				isStop := book.FinishLoading
				// 判断是否停更，不再检索
				if time.Now().Sub(result.UpdateAt) > 15*24*time.Hour {
					isStop = book.FinishEnd
				}
				// 更新书籍数据
				_, err = dao.Book.Ctx(ctx).Where("id = ?", bookVal.Id).Update(do.Book{
					IsFinsh:          isStop,
					LastBookSourceId: result.SourceId,
					LastUpdateAt:     gtime.New(result.UpdateAt),
					Cover:            result.Cover,
				})

			}()
		}

		break
	}

	wg.Wait()
}

func NewIUpdateBookCron() cron.ICron {
	return &UpdateBookCron{}
}
