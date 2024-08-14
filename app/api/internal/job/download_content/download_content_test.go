package download_content_test

import (
	"encoding/json"
	"fmt"
	_ "github.com/gogf/gf/contrib/drivers/mysql/v2"
	_ "github.com/gogf/gf/contrib/nosql/redis/v2"
	"github.com/hibiken/asynq"
	"golang.org/x/net/context"
	"jwz_easy/app/api/internal/const/collect_web"
	"jwz_easy/app/api/internal/job/download_content"
	_ "jwz_easy/app/api/internal/logic"
	"jwz_easy/app/api/internal/model"
	"jwz_easy/app/api/internal/model/entity"
	"jwz_easy/app/api/internal/service"
	"testing"
)

func TestDownloadContentJob_Handle(t *testing.T) {
	ctx := context.Background()
	job := download_content.NewIDownloadContentJob()
	data := []byte(`{
  "BookId": 85,
  "Index": 813,
  "Url": "http://www.43kanshu.com/xiaoshuo/94226663/123713207.html",
  "BookTitle": "重生九零丑小鸭致富记",
  "ChapterName": "第814章 能挣大钱的办法都写在刑法里面",
  "CollectWebId": 2
}`)
	ts := asynq.NewTask(download_content.DownloadContentName, data)
	err := job.Handle(ctx, ts)
	if err != nil {
		panic(err)
	}
}

func TestDownloadContentJob_Handle3(t *testing.T) {
	data := []byte(`{
  "BookId": 119,
  "Index": 69,
  "Url": "http://www.rmtxt.com/html/53/53117/30658399.html",
  "BookTitle": "蛮荒夫君甜甜哒",
  "ChapterName": "第70章 宇也会帮她怼人",
  "CollectWebId": 5
}`)
	ctx := context.Background()
	var payload download_content.DownloadContentPayload
	err := json.Unmarshal(data, &payload)
	if err != nil {
		panic(err)
	}
	var cw entity.CollectWeb
	err = service.CollectWeb().FirstCache(ctx, payload.CollectWebId, &cw)
	if err != nil {
		panic(err)
	}
	// 获取章节内容
	result, err := service.Collect().GetContent(ctx, model.CollectContentInput{
		BookName:    payload.BookTitle,
		Rules:       cw.Rule,
		CustomRules: cw.CustomRules,
		IsProxy:     cw.IsUseProxy == collect_web.IsUseProxyTrue,
		Index:       payload.Index,
		Url:         payload.Url,
		ChapterName: payload.ChapterName,
	})
	if err != nil {
		panic(err)
	}
	fmt.Println(result)
}

func TestDownloadContentJob_Handle2(t *testing.T) {
	ctx := context.Background()
	bookId := 1
	bookTitle := "女主们对反派的我满好感度？"

	bookInfo, err := service.Collect().BookInfoWithId(ctx, model.BookDataInput{
		BookId: uint32(bookId),
	})
	if err != nil {
		panic(err)
	}
	job := download_content.NewIDownloadContentJob()
	for index, bVal := range bookInfo.Chapters {
		data, _ := json.Marshal(download_content.DownloadContentPayload{
			BookId:       bookId,
			Index:        uint(index),
			Url:          bVal.Url,
			BookTitle:    bookTitle,
			CollectWebId: int(bookInfo.CollectWeb.Id),
			ChapterName:  bVal.Name,
		})
		ts := asynq.NewTask(download_content.DownloadContentName, data)
		err := job.Handle(ctx, ts)
		if err != nil {
			panic(err)
		}

		if index == 3 {
			return
		}
	}
}
