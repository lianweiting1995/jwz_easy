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
  "BookId": 218304,
  "Index": 1,
  "Url": "https://www.qishuta.org/du/1/11802/8590507.html",
  "BookTitle": "万年小老婆",
  "ChapterName": "第2章",
  "CollectWebId": 72
}`)
	err := job.Exec(ctx, data)
	if err != nil {
		panic(err)
	}
}

func TestDownloadContentJob_Handle3(t *testing.T) {
	data := []byte(`{
  "BookId": 3381,
  "Index": 13631,
  "Url": "https://www.qishuta.org/du/1/25896/46733624.html",
  "BookTitle": "带着农场混异界",
  "ChapterName": "第三百二十九章 名单",
  "CollectWebId": 72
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
	url, err := service.CollectWeb().FormatRequestUrl(ctx, model.FormatRequestInput{
		Url:        payload.Url,
		CollectWeb: &cw,
	})
	if err != nil {
		panic(err)
	}
	// 获取章节内容
	result, err := service.Collect().GetContent(ctx, model.CollectContentInput{
		Rules:       cw.Rule,
		CustomRules: cw.CustomRules,
		IsProxy:     cw.IsUseProxy == collect_web.IsUseProxyTrue,
		Url:         url,
		//BookName:    payload.BookTitle,
		//Index:       payload.Index,
		//ChapterName: payload.ChapterName,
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
