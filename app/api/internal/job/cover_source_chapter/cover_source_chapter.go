package cover_source_chapter

import (
	"database/sql"
	"encoding/json"
	"errors"
	"github.com/gogf/gf/v2/errors/gerror"
	"golang.org/x/net/context"
	event2 "jwz_easy/app/api/internal/composer/event"
	"jwz_easy/app/api/internal/const/collect_web"
	"jwz_easy/app/api/internal/dao"
	"jwz_easy/app/api/internal/event"
	"jwz_easy/app/api/internal/job"
	"jwz_easy/app/api/internal/model"
	"jwz_easy/app/api/internal/model/do"
	"jwz_easy/app/api/internal/model/entity"
	"jwz_easy/app/api/internal/service"
	"time"
)

var CoverSourceChapterJobName = "job:cover_source_chapter"

type CoverSourceChapterJob struct {
}

func (c CoverSourceChapterJob) Exec(ctx context.Context, bytes []byte) error {
	var payload CoverSourceChapterPayload
	err := json.Unmarshal(bytes, &payload)
	if err != nil {
		return gerror.Cause(err)
	}
	var source entity.BookSource
	err = dao.BookSource.Ctx(ctx).Where("id = ?", payload.SourceId).Scan(&source)
	if err != nil {
		return gerror.Cause(err)
	}
	if source.Content == nil || len(source.Content) == 0 {
		return nil
	}

	emptyFn := func() error {
		_, err = dao.BookSource.Ctx(ctx).Where("id = ?", payload.SourceId).Update(do.BookSource{
			Content:          []byte{},
			LastChapterName:  "",
			LastUpdateAt:     nil,
			ChapterLastIndex: 0,
			Chapters:         "[]",
			ChapterNumber:    0,
		})

		return gerror.Cause(err)
	}

	var collectWeb entity.CollectWeb
	err = service.CollectWeb().FirstCache(ctx, int(source.CollectWebId), &collectWeb)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return emptyFn()
		}
		return gerror.Cause(err)
	}
	uri, err := service.CollectWeb().FormatRequestUrl(ctx, model.FormatRequestInput{
		Url:        source.Url,
		CollectWeb: &collectWeb,
	})
	if err != nil {
		return gerror.Cause(err)
	}
	// 格式化章节数据
	var chapters []model.Chapter
	if source.Chapters != "" {
		err = json.Unmarshal([]byte(source.Chapters), &chapters)
		if err != nil {
			return gerror.Cause(err)
		}
	}

	output, err := service.Collect().AnalysisBookData(ctx, model.AnalysisBookInput{
		Url:           uri,
		Body:          source.Content,
		IsProxy:       collectWeb.IsUseProxy == collect_web.IsUseProxyTrue,
		LastPageIndex: source.ChapterLastIndex,
		Rules:         collectWeb.Rule,
		CustomRules:   collectWeb.CustomRules,
	})

	if err != nil {
		// 解析失败，清空数据
		err = emptyFn()
		return gerror.Cause(err)
	}

	chapters = service.BookSource().UniqueChapter(ctx, chapters, output.Chapters...)
	// 触发书籍数据更新
	err = event2.NewEvent().Process(event.BookSourceEvent, event.BookSourcePayload{
		SourceId:      payload.SourceId,
		Chapter:       chapters,
		LastPageIndex: output.LastPageIndex,
		Date:          time.Now(),
		BookId:        source.BookId,
		Uri:           output.LastRequestUri,
		LastUpdateAt:  output.LastUpdate,
	}, true)

	return gerror.Cause(err)
}

type CoverSourceChapterPayload struct {
	SourceId int `json:"source_id"`
}

func NewICoverSourceChapterJob() job.IHandle {
	return CoverSourceChapterJob{}
}
