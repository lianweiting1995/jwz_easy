package book

import (
	"context"
	err2 "jwz_easy/app/api/internal/err"
	"slices"
	"strings"
	"time"

	"github.com/gogf/gf/v2/frame/g"

	"jwz_easy/app/api/internal/dao"
	"jwz_easy/app/api/internal/model/entity"

	"github.com/gogf/gf/v2/errors/gcode"
	"github.com/gogf/gf/v2/errors/gerror"

	"jwz_easy/app/api/internal/const/book_log"
	"jwz_easy/app/api/internal/event"
	"jwz_easy/app/api/internal/global"
	"jwz_easy/app/api/internal/model"
	"jwz_easy/app/api/internal/service"

	"jwz_easy/app/api/api/book/v1"
)

func (c *ControllerV1) BookDetail(ctx context.Context, req *v1.BookDetailReq) (res *v1.BookDetailRes, err error) {
	bookId, err := global.IdConfuse.Decode(req.ID)
	if err != nil {
		return nil, gerror.NewCode(gcode.CodeOperationFailed, err2.BookIdInvalidErr.Error())
	}

	result, err := service.Book().Detail(ctx, model.BookDetailInput{
		ID: int(bookId),
	})

	if err != nil {
		return nil, gerror.NewCode(gcode.CodeOperationFailed, err.Error())
	}

	var (
		isCollect            bool      // 是否收藏
		lastReadChapterIndex uint      // 阅读进度
		lastReadTime         time.Time // 上次阅读时间
		lastBookSourceId     uint      // 阅读源的ID
	)
	uid := ctx.Value("uid").(int64)
	if uid != 0 {
		// 是否收藏
		collectRecord, err := dao.UserCollectBook.Ctx(ctx).Where("uid = ?", uid).Fields("id").One()
		if err != nil {
			return nil, gerror.NewCode(gcode.CodeOperationFailed, err.Error())
		}
		if !collectRecord.IsEmpty() {
			isCollect = true
		}

		// 阅读进度
		readRecord, err := dao.UserReadHistory.Ctx(ctx).Where("user_id = ? and book_id = ?", uid, req.ID).OrderDesc("updated_at").One()
		if err != nil {
			return nil, gerror.NewCode(gcode.CodeOperationFailed, err.Error())
		}
		if !readRecord.IsEmpty() {
			var read entity.UserReadHistory
			err = readRecord.Struct(&read)
			if err != nil {
				return nil, gerror.NewCode(gcode.CodeOperationFailed, err.Error())
			}
			lastBookSourceId = read.SourceId
			lastReadTime = read.UpdatedAt.Time
		}
	}

	// 获取章节目录
	bookSourceOutput, err := service.BookSource().GetCollectSources(ctx, model.GetCollectSourcesInput{
		BookId: int(bookId),
	})
	if err != nil {
		return
	}
	var sources []v1.Source
	if bookSourceOutput.Sources != nil {
		for _, val := range bookSourceOutput.Sources {
			id, err := global.IdConfuse.Encode(int64(val.Id))
			if err != nil {
				return nil, gerror.NewCode(gcode.CodeOperationFailed, err.Error())
			}
			sources = append(sources, v1.Source{
				Id:         id,
				Url:        val.Url,
				WebName:    val.WebName,
				Rule:       val.Rule,
				CustomRule: val.CustomRule,
			})
		}
	}

	// 采集第一个章节数据
	var (
		firstChapterContent string
		chapters            []v1.Chapter
		contents            []string
	)
	if len(bookSourceOutput.Sources) > 0 {
		// 获取已经采集过的章节源
		var detailSource *model.CollectSource
		for _, val := range bookSourceOutput.Sources {
			if val.Content != nil {
				detailSource = &val
				break
			}
		}
		if detailSource == nil {
			detailSource = &bookSourceOutput.Sources[0]
		}

		// 是否进行采集
		data := detailSource.Content
		if data == nil || len(data) == 0 || (!result.IsFinish && time.Now().Sub(detailSource.LastCollect) > time.Hour*24) {
			data = nil
		}
		// 解析章节数据
		chaptersOutput, err := service.Collect().Chapters(ctx, model.CollectChapterInput{
			Url:         detailSource.Url,
			Rules:       detailSource.Rule,
			CustomRules: detailSource.CustomRule,
			Data:        data,
			IsProxy:     detailSource.IsProxy,
		})
		if err == nil {
			// 插入采集的数据
			if data == nil && chaptersOutput.Content != nil {
				_ = global.Event.Process(context.TODO(), event.BookSourceEvent, event.BookSourcePayload{
					SourceId: int(detailSource.Id),
					Content:  chaptersOutput.Content,
					Date:     time.Now(),
				}, false)
			}

			// 获取章节数据
			chapterLen := len(chaptersOutput.Chapters)
			var outputChapters []model.Chapter
			ChapterIndex := 0
			if chapterLen >= 3 {
				outputChapters = chaptersOutput.Chapters[chapterLen-3:]
				ChapterIndex = chapterLen - 3
			} else {
				outputChapters = chaptersOutput.Chapters
			}
			for index, val := range outputChapters {
				chapters = append(chapters, v1.Chapter{
					Index: ChapterIndex + index,
					Name:  val.Name,
					Url:   val.Url,
				})
			}
			slices.Reverse(chapters)

			// 采集第一章的数据展示
			firstChapter := chaptersOutput.Chapters[0]
			contentOutput, err := service.Collect().Content(ctx, model.CollectContentInput{
				BookName:     result.Title,
				Rules:        detailSource.Rule,
				CustomRules:  detailSource.CustomRule,
				IsProxy:      detailSource.IsProxy,
				Index:        1,
				BookSourceId: detailSource.Id,
				Url:          firstChapter.Url,
				ChapterName:  firstChapter.Name,
			})
			if err != nil {
				g.Log().Errorf(ctx, "get content failed!! +%v", err)
			}
			if contentOutput != nil {
				firstChapterContent = string(contentOutput.Content)
			}
			contents = strings.Split(firstChapterContent, "\\n")
		} else {
			g.Log().Errorf(ctx, "collect [%d] content failed!%+v", detailSource.Id, err)
		}
	}

	// 添加监听事件
	t := time.Now().Format(time.TimeOnly)
	tArr := strings.Split(t, ":")
	_ = global.Event.Process(context.Background(), event.BookLogEvent, event.BookLogPayload{
		BookId:       uint(bookId),
		FromAnalysis: book_log.SourceLocal,
		Date:         time.Now().Format(time.DateOnly),
		Hour:         tArr[0],
	}, false)

	return &v1.BookDetailRes{
		ID:                  req.ID,
		Title:               result.Title,
		Desc:                result.Description,
		Icon:                result.Cover,
		Author:              result.Author,
		Sources:             sources,
		IsCollect:           isCollect,
		LastReadSourceId:    lastBookSourceId,
		LastIndex:           lastReadChapterIndex,
		LastReadTime:        lastReadTime,
		LastUpdate:          result.LastUpdate,
		FirstChapterContent: contents,
		Chapters:            chapters,
	}, nil
}
