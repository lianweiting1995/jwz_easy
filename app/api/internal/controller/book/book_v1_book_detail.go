package book

import (
	"context"
	err2 "jwz_easy/app/api/internal/err"
	"strings"
	"time"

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
			lastReadChapterIndex = read.ReadChapterIndex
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
				Id:      id,
				WebName: val.WebName,
			})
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

	var lastReadSourceId string
	if lastBookSourceId != 0 {
		lastReadSourceId, err = global.IdConfuse.Encode(int64(lastBookSourceId))
		if err != nil {
			return nil, gerror.NewCode(gcode.CodeOperationFailed, err.Error())
		}
	}

	return &v1.BookDetailRes{
		ID:               req.ID,
		Title:            result.Title,
		Desc:             result.Description,
		Icon:             result.Cover,
		Author:           result.Author,
		Sources:          sources,
		IsCollect:        isCollect,
		Status:           result.Status,
		LastReadSourceId: lastReadSourceId,
		LastIndex:        lastReadChapterIndex,
		LastReadTime:     lastReadTime.Format(time.DateTime),
		LastUpdate:       result.LastUpdate.Format(time.DateTime),
	}, nil
}
