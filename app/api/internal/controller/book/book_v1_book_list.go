package book

import (
	"context"
	ctx2 "jwz_easy/app/api/internal/const/ctx"
	"jwz_easy/app/api/internal/global"
	"strings"

	"jwz_easy/app/api/api/book/v1"
	"jwz_easy/app/api/internal/model"
	"jwz_easy/app/api/internal/service"
)

func (c *ControllerV1) BookList(ctx context.Context, req *v1.BookListReq) (res *v1.BookListRes, err error) {
	var ids []int
	if req.Ids != "" {
		for _, id := range strings.Split(req.Ids, ",") {
			var lId int64
			lId, err = global.IdConfuse.Decode(id)
			if err == nil {
				ids = append(ids, int(lId))
			}
		}
	}

	if req.Keyword != "" {
		// 异步加入检索数据
		go func() {
			var uid uint
			if ctx.Value(ctx2.UID) != nil {
				uid = uint(ctx.Value(ctx2.UID).(int64))
			}
			_ = service.SearchHistory().Push(context.Background(), model.SearchInput{
				Keyword: req.Keyword,
				Uid:     uid,
			})
		}()
	}

	result, err := service.Book().List(ctx, model.BookListInput{
		PageSize:     req.Limit,
		Keyword:      req.Keyword,
		CategoryId:   req.CategoryId,
		TagId:        req.TagId,
		AuthorId:     req.AuthorId,
		FilterType:   req.FilterType,
		Ids:          ids,
		LastUpdateAt: req.LastUpdateAt,
		Sex:          req.Sex,
	})

	var list []v1.BookListDetail
	if err == nil {
		list, err = modelBookListFormat(ctx, result.Books)
	}

	if err != nil {
		return
	}

	return &v1.BookListRes{
		Items: list,
		Total: result.Count,
	}, nil
}
