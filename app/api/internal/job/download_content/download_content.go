package download_content

import (
	"encoding/json"
	"github.com/gogf/gf/v2/errors/gerror"
	"github.com/hibiken/asynq"
	"golang.org/x/net/context"
	"jwz_easy/app/api/internal/const/collect_web"
	"jwz_easy/app/api/internal/job"
	"jwz_easy/app/api/internal/model"
	"jwz_easy/app/api/internal/model/entity"
	"jwz_easy/app/api/internal/service"
)

// DownloadContentName 投递的名称
var DownloadContentName = "job:download_content"

type DownloadContentPayload struct {
	BookId       int    // 书籍ID
	Index        uint   // 索引
	Url          string // 访问链接
	BookTitle    string // 书籍名称
	ChapterName  string // 章节名称
	CollectWebId int    // 采集的站点ID
}

type DownloadContentJob struct {
}

func (d DownloadContentJob) Handle(ctx context.Context, task *asynq.Task) error {
	var payload DownloadContentPayload
	err := json.Unmarshal(task.Payload(), &payload)
	if err != nil {
		return err
	}

	var cw entity.CollectWeb
	err = service.CollectWeb().FirstCache(ctx, payload.CollectWebId, &cw)
	if err != nil {
		return gerror.Cause(err)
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
		return gerror.Cause(err)
	}

	downloadResult, err := service.Book().SaveBookToDisk(ctx, model.SaveBookToDiskInput{
		Id:          payload.BookId,
		Data:        result,
		Title:       payload.BookTitle,
		ChapterName: payload.ChapterName,
		Index:       int(payload.Index),
	})

	if err != nil {
		return gerror.Cause(err)
	}

	err = service.Book().SaveBookChapters(ctx, model.SaveBookChapterInput{
		BookId:      payload.BookId,
		ChapterName: payload.ChapterName,
		Index:       int(payload.Index),
		Path:        downloadResult.RelatePath,
	})

	return gerror.Cause(err)
}

func NewIDownloadContentJob() job.Job {
	return DownloadContentJob{}
}
