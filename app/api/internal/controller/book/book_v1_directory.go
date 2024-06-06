package book

import (
	"context"
	"errors"
	"fmt"
	"github.com/gogf/gf/v2/frame/g"
	err2 "jwz_easy/app/api/internal/err"
	"jwz_easy/app/api/internal/event"
	"jwz_easy/app/api/internal/global"
	"jwz_easy/app/api/internal/model"
	"jwz_easy/app/api/internal/service"
	"strings"
	"time"

	"github.com/gogf/gf/v2/errors/gcode"
	"github.com/gogf/gf/v2/errors/gerror"

	"jwz_easy/app/api/api/book/v1"
)

func (c *ControllerV1) Directory(ctx context.Context, req *v1.DirectoryReq) (res *v1.DirectoryRes, err error) {
	sourceEncodeId := req.SourceId

	// 解析ID，判断ID是否异常
	sourceId, err := global.IdConfuse.Decode(sourceEncodeId)
	if err != nil {
		return nil, gerror.NewCode(gcode.CodeOperationFailed, err2.BookIdInvalidErr.Error())
	}

	// 前置拦截器，判断链接是否异常
	if errVal := getSourceErr(ctx, int(sourceId)); errVal != nil {
		return nil, gerror.NewCode(gcode.CodeOperationFailed, errVal.Error())
	}

	defer func() {
		if err != nil && strings.Contains(err.Error(), "Client.Timeout exceeded") {
			_ = pushSourceErr(ctx, int(sourceId), err)
		}
	}()

	// 获取源信息
	sourceResult, err := service.Book().ChaptersSource(ctx, model.BookChapterSourceIntput{
		BookSourceId: int(sourceId),
	})
	if err != nil {
		return nil, gerror.NewCode(gcode.CodeOperationFailed, err.Error())
	}

	// 格式化章节数据
	data := sourceResult.Content
	if data == nil || len(data) == 0 || (!sourceResult.IsFinsh && time.Now().Sub(sourceResult.LastCollect) > time.Hour*24) {
		data = nil
	}
	contentResult, err := service.Collect().Chapters(ctx, model.CollectChapterInput{
		Url:         sourceResult.Url,
		Data:        data,
		Rules:       sourceResult.Rule,
		CustomRules: sourceResult.CustomRule,
		IsProxy:     sourceResult.IsProxy,
	})
	if err != nil {
		return nil, gerror.NewCode(gcode.CodeOperationFailed, err.Error())
	}

	// 插入信息
	if contentResult.Content != nil && data == nil {
		_ = global.Event.Process(context.TODO(), event.BookSourceEvent, event.BookSourcePayload{
			SourceId: int(sourceId),
			Content:  contentResult.Content,
			Date:     time.Now(),
		}, false)
	}

	var items []v1.BookChapter
	for index, val := range contentResult.Chapters {
		items = append(items, v1.BookChapter{
			Name:  val.Name,
			Index: index + 1,
		})
	}

	return &v1.DirectoryRes{
		Items: items,
	}, nil
}

// sourceErrKey 获取错误缓存key
func sourceErrKey(sourceId int) string {
	return fmt.Sprintf("err:book_source:%d", sourceId)
}

// getSourceErr 检测错误缓存
func getSourceErr(ctx context.Context, sourceId int) error {
	key := sourceErrKey(sourceId)
	v, err := g.Redis().Get(ctx, key)
	if err != nil {
		return err
	}
	if v.IsEmpty() {
		return nil
	}

	return errors.New(v.String())
}

// pushSourceErr 加入错误缓存
func pushSourceErr(ctx context.Context, sourceId int, err error) error {
	key := sourceErrKey(sourceId)
	return g.Redis().SetEX(ctx, key, err.Error(), 120)
}
