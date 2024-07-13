package download_book_cover

import (
	"context"
	"encoding/json"
	"jwz_easy/app/api/internal/composer/queue"
	"jwz_easy/app/api/internal/cron"
	"jwz_easy/app/api/internal/dao"
	"jwz_easy/app/api/internal/helper"
	"jwz_easy/app/api/internal/job/download_pic"
	"jwz_easy/app/api/internal/model"
	"jwz_easy/app/api/internal/model/entity"
	"strings"
	"sync"
	"time"

	"github.com/gogf/gf/v2/container/gvar"
	"github.com/gogf/gf/v2/frame/g"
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

	// 获取存放的路径
	var pathVar *gvar.Var
	pathVar, err = g.Cfg().Get(ctx, "cover.path")
	if err != nil {
		return
	}
	savePath := pathVar.String()

	q := queue.NewQueue()

	maxNumber := 100000
	minNumber := 0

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

			second := int(helper.RandNumber(int64(minNumber), int64(maxNumber)))
			err := q.SendDelayJob(context.Background(), download_pic.DownloadPicJobName, download_pic.DownloadPicPayload{
				SourcePic: book.Cover,
				SavePath:  "/" + strings.Trim(savePath, "/"),
				Type:      download_pic.BookCover,
				BookId:    book.Id,
			}, time.Duration(second)*time.Second)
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
