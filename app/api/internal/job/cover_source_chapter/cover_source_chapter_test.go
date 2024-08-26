package cover_source_chapter_test

import (
	"encoding/json"
	_ "github.com/gogf/gf/contrib/drivers/mysql/v2"
	_ "github.com/gogf/gf/contrib/nosql/redis/v2"
	"github.com/gogf/gf/v2/frame/g"
	"golang.org/x/net/context"
	"jwz_easy/app/api/internal/composer/event"
	"jwz_easy/app/api/internal/conf"
	"jwz_easy/app/api/internal/dao"
	"jwz_easy/app/api/internal/global"
	"jwz_easy/app/api/internal/job/cover_source_chapter"
	_ "jwz_easy/app/api/internal/logic"
	"jwz_easy/app/api/internal/model/entity"
	"jwz_easy/app/api/internal/register"
	"sync"
	"testing"
	"time"
)

func TestCoverSourceChapterJob_Exec(t *testing.T) {
	ctx := context.TODO()
	global.Event = event.NewEvent()
	global.Event.Init(conf.Listeners)

	register.GofundInit(ctx)
	time.Sleep(1 * time.Second)

	var books []entity.BookSource
	err := dao.BookSource.Ctx(ctx).
		//Where("collect_web_id = ?", 1).
		Where(`content is not null and content <> ''`).
		//Where("id = ?", 3325).
		Fields("id").
		Limit(10000).
		Scan(&books)
	if err != nil {
		panic(err)
	}

	wg := sync.WaitGroup{}
	ch := make(chan int, 30)

	for _, val := range books {
		ch <- 1
		wg.Add(1)
		go func(val entity.BookSource) {
			defer func() {
				<-ch
				wg.Done()
				if recover() != nil {
					g.Log().Errorf(ctx, "No.%d recover failed! %+v", val.Id, err)
					panic("xxxxxx")
				}
			}()
			data, _ := json.Marshal(cover_source_chapter.CoverSourceChapterPayload{
				SourceId: int(val.Id),
			})

			j := cover_source_chapter.NewICoverSourceChapterJob()
			err := j.Exec(ctx, data)
			if err != nil {
				g.Log().Errorf(ctx, "No.%d cover failed! %+v", val.Id, err)
			} else {
				g.Log().Infof(ctx, "No.%d cover success!", val.Id)
			}
		}(val)

	}
	wg.Wait()

	time.Sleep(3 * time.Second)
}
