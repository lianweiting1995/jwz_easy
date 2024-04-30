package book

import (
	"context"
	"github.com/gogf/gf/v2/frame/g"
	"jwz_easy/app/api/internal/model"
	"jwz_easy/app/api/internal/service"
	"time"

	"github.com/gogf/gf/v2/errors/gcode"
	"github.com/gogf/gf/v2/errors/gerror"

	"jwz_easy/app/api/api/book/v1"
)

func (c *ControllerV1) Directory(ctx context.Context, req *v1.DirectoryReq) (res *v1.DirectoryRes, err error) {
	sourceId := req.SourceId

	// 获取源信息
	sourceResult, err := service.Book().ChaptersSource(ctx, model.BookChapterSourceIntput{
		BookSourceId: sourceId,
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
		go func() {
			err := service.BookSource().UpdateWithId(context.TODO(), model.BookSourceUpdateWithIdInput{
				Id:            sourceId,
				Content:       contentResult.Content,
				LastCollectAt: time.Now(),
			})
			if err != nil {
				g.Log().Errorf(ctx, "update book source content failed!! \n %+v", err)
			}
		}()
	}

	items := []v1.BookChapter{}
	for _, val := range contentResult.Chapters {
		items = append(items, v1.BookChapter{
			Name: val.Name,
			Url:  val.Url,
		})
	}

	return &v1.DirectoryRes{
		Items: items,
	}, nil
}
