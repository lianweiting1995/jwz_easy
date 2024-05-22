package index

import (
	"context"

	"github.com/gogf/gf/v2/errors/gcode"
	"github.com/gogf/gf/v2/errors/gerror"

	"jwz_easy/app/api/api/index/v1"
	"jwz_easy/app/api/internal/model"
	"jwz_easy/app/api/internal/service"
)

func (c *ControllerV1) BookList(ctx context.Context, req *v1.BookListReq) (res *v1.BookListRes, err error) {
	var (
		books  []model.Book
		result *model.BookListTabOutput
	)
	switch req.Type {
	case "recommend":
		result, err = service.Book().BookListWithRecommend(ctx, model.BookListTabInput{
			Limit: 10,
		})
	case "new":
		result, err = service.Book().BookListWithNew(ctx, model.BookListTabInput{
			Limit: 10,
		})
	case "finish":
		result, err = service.Book().BookListWithFinish(ctx, model.BookListTabInput{
			Limit: 10,
		})
	}
	if err != nil {
		return nil, gerror.NewCode(gcode.CodeOperationFailed, err.Error())
	}
	books = result.Items
	var reBooks []v1.Book
	for _, bookVal := range books {
		tags := []v1.BookTag{}
		cates := []v1.BookCate{}
		for _, val := range bookVal.Tags {
			tags = append(tags, v1.BookTag{
				Id:   val.Id,
				Name: val.Name,
			})
		}
		for _, val := range bookVal.Cates {
			cates = append(cates, v1.BookCate{
				ID:   val.ID,
				Name: val.Name,
			})
		}

		reBooks = append(reBooks, v1.Book{
			Id:          bookVal.Id,
			Author:      bookVal.Author,
			Title:       bookVal.Title,
			Cover:       bookVal.Cover,
			Description: bookVal.Description,
			Tags:        tags,
			Cates:       cates,
			IsFinish:    bookVal.IsFinish,
		})
	}
	return &v1.BookListRes{
		Items: reBooks,
	}, nil
}
