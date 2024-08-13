package book

import (
	"github.com/gogf/gf/v2/errors/gerror"
	"golang.org/x/net/context"
	v1 "jwz_easy/app/api/api/book/v1"
	"jwz_easy/app/api/internal/global"
	"jwz_easy/app/api/internal/model"
)

// modelBookListFormat 模型列表转化为输出列表
func modelBookListFormat(ctx context.Context, books []model.Book) ([]v1.BookListDetail, error) {
	var items []v1.BookListDetail

	confuse := global.IdConfuse

	for _, val := range books {
		var (
			tags       []v1.BookTag
			categories []v1.BookCategory
		)

		if val.Tags != nil {
			for _, val := range val.Tags {
				tags = append(tags, v1.BookTag{
					ID:   val.Id,
					Name: val.Name,
				})
			}
		}

		if val.Cates != nil {
			for _, val := range val.Cates {
				categories = append(categories, v1.BookCategory{
					ID:   val.ID,
					Name: val.Name,
				})
			}
		}

		id, err := confuse.Encode(int64(val.Id))
		if err != nil {
			return nil, gerror.Cause(err)
		}
		items = append(items, v1.BookListDetail{
			ID:           id,
			Title:        val.Title,
			Desc:         val.Description,
			Icon:         val.Cover,
			Author:       val.Author,
			Tags:         tags,
			Cates:        categories,
			LastUpdateAt: val.LastUpdate.String(),
			AddAt:        val.AddAt.String(),
		})
	}

	return items, nil
}
