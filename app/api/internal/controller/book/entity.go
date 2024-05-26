package book

import (
	v1 "jwz_easy/app/api/api/book/v1"
	"jwz_easy/app/api/internal/model"
)

// modelBookListCover 模型列表转化为输出列表
func modelBookListCover(books []model.Book) []v1.BookListDetail {
	var items []v1.BookListDetail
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

		items = append(items, v1.BookListDetail{
			ID:     val.Id,
			Title:  val.Title,
			Desc:   val.Description,
			Icon:   val.Cover,
			Author: val.Author,
			Tags:   tags,
			Cates:  categories,
		})
	}

	return items
}
