package book

import (
	"context"
	"jwz_easy/app/api/internal/dao"
	"jwz_easy/app/api/internal/helper"
	"jwz_easy/app/api/internal/model"
	"jwz_easy/app/api/internal/model/entity"
	"jwz_easy/app/api/internal/service"
	"net/url"
	"time"

	"github.com/gogf/gf/v2/errors/gerror"

	"jwz_easy/app/api/admin/book/v1"
)

func (c *ControllerV1) BookCreate(ctx context.Context, req *v1.BookCreateReq) (res *v1.BookCreateRes, err error) {
	var category entity.Category
	err = dao.Category.Ctx(ctx).Where("id = ?", req.CategoryId).Scan(&category)
	if err != nil {
		return nil, gerror.Cause(err)
	}

	_, err = service.Book().SaveBook(ctx, model.SaveBookInput{
		Category: category,
		Author:   req.Author,
		BookName: req.Title,
		Sources: helper.Iterate[string, model.BookSource](req.Sources, func(s string) model.BookSource {
			return model.BookSource{
				Url:           s,
				ChapterNumber: 0,
				LastChapter:   "",
			}
		}),
		Domains: helper.Iterate[string, string](req.Sources, func(s string) string {
			parseUrl, err := url.Parse(s)
			if err == nil {
				return parseUrl.Hostname()
			}
			return ""
		}),
		BookIntro:  req.Description,
		Tags:       req.Tags,
		BookFinish: req.IsFinish,
		Cover:      req.Cover,
		AddTime:    time.Now().Unix(),
		UpTime:     time.Now().String(),
	})

	return nil, gerror.Cause(err)
}
