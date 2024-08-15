package download_content_test

import (
	"encoding/json"
	"fmt"
	_ "github.com/gogf/gf/contrib/drivers/mysql/v2"
	_ "github.com/gogf/gf/contrib/nosql/redis/v2"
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
  "BookId": 89,
  "Index": 303,
  "Url": "http://www.mibaogexs.com/39_39058/694741.html",
  "BookTitle": "没有人比我更快（某综漫的绝对神速）",
  "ChapterName": "第296章 ——Let's go ahead！",
  "CollectWebId": 4
}`)
	err := job.Exec(ctx, data)
	if err != nil {
		panic(err)
	}
}

func TestDownloadContentJob_Handle3(t *testing.T) {
	data := []byte(`{
  "BookId": 89,
  "Index": 303,
  "Url": "http://www.mibaogexs.com/39_39058/694741.html",
  "BookTitle": "没有人比我更快（某综漫的绝对神速）",
  "ChapterName": "第296章 ——Let's go ahead！",
  "CollectWebId": 4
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
		err := job.Exec(ctx, data)
		if err != nil {
			panic(err)
		}

		if index == 3 {
			return
		}
	}
}
