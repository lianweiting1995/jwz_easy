package download_book_cover

import (
	"context"
	"encoding/json"
	"fmt"
	"github.com/gogf/gf/v2/container/gvar"
	"github.com/gogf/gf/v2/frame/g"
	"jwz_easy/app/api/internal/composer/queue"
	"jwz_easy/app/api/internal/const/collect_web"
	"jwz_easy/app/api/internal/cron"
	"jwz_easy/app/api/internal/dao"
	"jwz_easy/app/api/internal/job/download_pic"
	"jwz_easy/app/api/internal/model"
	"jwz_easy/app/api/internal/model/entity"
	"jwz_easy/app/api/internal/service"
	"net/url"
	"slices"
	"strings"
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

	// 获取存放的路径
	var pathVar *gvar.Var
	pathVar, err = g.Cfg().Get(ctx, "book.cover_path")
	if err != nil {
		return
	}
	savePath := pathVar.String()

	q := queue.NewQueue()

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

			urlParse, err := url.Parse(book.Cover)
			if err != nil {
				return
			}
			pathArr := strings.Split(urlParse.Path, ".")
			fileName := "cover"
			if len(pathArr) > 1 {
				suffix := pathArr[len(pathArr)-1]
				allowSuffix := []string{"jpg", "jpeg", "png"}
				if slices.Contains[[]string, string](allowSuffix, strings.ToLower(suffix)) {
					fileName = fmt.Sprintf("cover.%s", suffix)
				}
			}

			// 重新格式化，处理域名
			var collectWeb entity.CollectWeb
			err = service.CollectWeb().FirstCacheWithDomain(ctx, urlParse.Host, &collectWeb)
			if err != nil {
				return
			}
			requestUrl, err := service.CollectWeb().FormatRequestUrl(ctx, model.FormatRequestInput{
				Url:        book.Cover,
				CollectWeb: &collectWeb,
			})
			if err != nil {
				return
			}

			err = q.SendJob(context.Background(), download_pic.DownloadPicJobName, download_pic.DownloadPicPayload{
				SourcePic: requestUrl,
				SavePath:  fmt.Sprintf("/%s/%08d", strings.Trim(savePath, "/"), book.Id),
				FileName:  fileName,
				Type:      download_pic.BookCover,
				BookId:    book.Id,
				IsProxy:   collectWeb.IsUseProxy == collect_web.IsUseProxyTrue,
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
