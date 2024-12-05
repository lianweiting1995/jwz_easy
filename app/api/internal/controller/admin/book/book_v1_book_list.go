package book

import (
	"context"
	"fmt"
	"jwz_easy/app/api/admin/book/v1"
	"jwz_easy/app/api/internal/const/book"
	"jwz_easy/app/api/internal/const/collect_web"
	"jwz_easy/app/api/internal/dao"
	"jwz_easy/app/api/internal/helper"
	"jwz_easy/app/api/internal/model/entity"
	"jwz_easy/app/api/internal/service"
	"os"
)

type bookDetail struct {
	entity.Book
	ChapterLen int `json:"chapter_len"`
}

func (c *ControllerV1) BookList(ctx context.Context, req *v1.BookListReq) (res *v1.BookListRes, err error) {
	var bookList []bookDetail

	d := dao.Book.Ctx(ctx)

	if req.CategoryId != 0 {
		d = d.WhereIn("id", dao.BookCategoryRelation.Ctx(ctx).Where("category_id = ?", req.CategoryId).Fields("book_id"))
	}

	if req.TagId != 0 {
		d = d.WhereIn("id", dao.BookTagRelation.Ctx(ctx).Where("tag_id = ?", req.TagId).Fields("book_id"))
	}

	if req.CollectWebId != 0 {
		d = d.Where("exists (?)",
			dao.BookSource.Ctx(ctx).
				Where("collect_web_id = ?", req.CollectWebId).
				Where("book.id=book_source.book_id").
				Fields(1),
		)
	}

	// 检索等待更新的数据
	if req.WaitUpdate {
		d = d.WhereNull("last_update_at")
	} else {
		// 筛选指定区间的数据
		if req.StartLastUpdateAt != "" {
			d = d.WhereGTE("last_update_at", fmt.Sprintf("%s 00:00:00", req.StartLastUpdateAt))
		}
		if req.EndLastUpdateAt != "" {
			d = d.WhereLTE("last_update_at", fmt.Sprintf("%s 23:59:59", req.EndLastUpdateAt))
		}
	}

	if req.IsFinish {
		d = d.Where("is_finish = ?", book.FinishEnd)
	}

	if req.SortField != "" {
		if req.SortOrder == "ascend" {
			d = d.OrderAsc(req.SortField)
		} else {
			d = d.OrderDesc(req.SortField)
		}
	} else {
		d = d.OrderDesc("id")
	}

	if req.Keyword != "" {
		switch req.KeywordType {
		case "id":
			d = d.Where("id", req.Keyword)
		case "author":
			d = d.WhereIn("author_id", dao.Author.Ctx(ctx).
				Fields("id").
				WhereLike("name", fmt.Sprintf("%%%s%%", req.Keyword)),
			)
		default:
			if req.Match == 0 {
				d = d.WhereLike("title", req.Keyword+"%")
			} else {
				d = d.WhereLike("title", "%"+req.Keyword+"%")
			}
		}
	}

	if req.AuthorId != 0 {
		d = d.Where("author_id = ?", req.AuthorId)
	}

	if req.IsRecommend != nil {
		d = d.Where("is_recommend = ?", req.IsRecommend)
	}

	if req.IsShow != nil {
		d = d.Where("is_show = ?", req.IsShow)
	}

	count, err := d.Count()
	if err != nil {
		return nil, err
	}
	if count == 0 {
		return &v1.BookListRes{
			List: []v1.Book{},
		}, nil
	}

	err = d.Fields("id", "is_finish", "description", "title", "author_id", "cover", "cover_path",
		"last_update_at", "created_at", "updated_at", "JSON_LENGTH(download_chapters) as chapter_len",
		"download_book_source_id", "is_show", "is_recommend").
		OrderDesc("id").Page(req.Page, req.PageSize).Scan(&bookList)
	if err != nil {
		return
	}

	if bookList == nil {
		return &v1.BookListRes{
			List: []v1.Book{},
		}, nil
	}

	list := helper.Iterate[bookDetail, *v1.Book](bookList, func(book bookDetail) *v1.Book {
		b := formatBook(ctx, book)
		return &b
	})

	books := helper.Iterate[bookDetail, entity.Book](bookList, func(detail bookDetail) entity.Book {
		return detail.Book
	})
	// 获取作者信息
	err = getAuthors(ctx, books, list)
	if err != nil {
		return nil, err
	}

	// 获取分类信息
	err = getCategory(ctx, books, list)
	if err != nil {
		return nil, err
	}

	// 获取标签信息
	err = getTags(ctx, books, list)
	if err != nil {
		return nil, err
	}

	err = getSources(ctx, books, list)

	if err != nil {
		return nil, err
	}

	return &v1.BookListRes{
		List: helper.Iterate[*v1.Book, v1.Book](list, func(book *v1.Book) v1.Book {
			return *book
		}),
		Total: count,
	}, nil
}

func formatBook(ctx context.Context, book bookDetail) v1.Book {
	return v1.Book{
		ID:          book.Id,
		Title:       book.Title,
		Desc:        book.Description,
		AuthorId:    book.AuthorId,
		Cover:       service.Book().GetCover(ctx, book.Book),
		IsFinish:    book.IsFinish,
		IsShow:      book.IsShow,
		IsRecommend: book.IsRecommend,

		LastUpdateAt:       book.LastUpdateAt.String(),
		CreateAt:           book.CreatedAt.String(),
		UpdateAt:           book.UpdatedAt.String(),
		DownloadChapterLen: book.ChapterLen,
		DownloadSourceId:   book.DownloadBookSourceId,
	}
}

func getAuthors(ctx context.Context, books []entity.Book, returnBook []*v1.Book) error {
	authorIds := helper.Iterate[entity.Book, int](books, func(book entity.Book) int {
		return int(book.AuthorId)
	})

	var authors []entity.Author
	err := dao.Author.Ctx(ctx).WhereIn("id", authorIds).Scan(&authors)
	if err != nil {
		return err
	}
	authorMap := helper.Map[entity.Author, uint, string](authors, func(item entity.Author, result map[uint]string) {
		result[item.Id] = item.Name
	})

	helper.Each[v1.Book](returnBook, func(book *v1.Book) {
		if author, ok := authorMap[book.AuthorId]; ok {
			book.Author = author
		}
	})

	return nil
}

func getCategory(ctx context.Context, books []entity.Book, returnBook []*v1.Book) error {
	bookIds := helper.Iterate[entity.Book, uint](books, func(book entity.Book) uint {
		return book.Id
	})

	var categoryRelation []entity.BookCategoryRelation
	err := dao.BookCategoryRelation.Ctx(ctx).WhereIn("book_id", bookIds).Scan(&categoryRelation)
	if err != nil {
		return err
	}
	bookCategoryRelation := helper.Map[entity.BookCategoryRelation, uint, []uint](categoryRelation, func(item entity.BookCategoryRelation, result map[uint][]uint) {
		result[item.BookId] = append(result[item.BookId], item.CategoryId)
	})

	categoryIds := helper.Iterate[entity.BookCategoryRelation, uint](categoryRelation, func(relation entity.BookCategoryRelation) uint {
		return relation.CategoryId
	})
	var categories []entity.Category
	err = dao.Category.Ctx(ctx).WhereIn("id", categoryIds).Fields("id", "name").Scan(&categories)
	if err != nil {
		return err
	}
	categoryMap := helper.Map[entity.Category, uint, string](categories, func(item entity.Category, result map[uint]string) {
		result[item.Id] = item.Name
	})

	helper.Each[v1.Book](returnBook, func(v *v1.Book) {
		if bookCategoryIds, ok := bookCategoryRelation[v.ID]; ok {
			var cates = helper.Iterate[uint, v1.Category](bookCategoryIds, func(u uint) v1.Category {
				c := v1.Category{
					ID: u,
				}
				if category, ok := categoryMap[u]; ok {
					c.Name = category
				}
				return c
			})
			if len(cates) > 0 {
				v.Category = cates[0]
			}
		}
	})

	return nil
}

func getTags(ctx context.Context, books []entity.Book, returnBook []*v1.Book) error {
	bookIds := helper.Iterate[entity.Book, uint](books, func(book entity.Book) uint {
		return book.Id
	})

	var tagRelation []entity.BookTagRelation
	err := dao.BookTagRelation.Ctx(ctx).WhereIn("book_id", bookIds).Scan(&tagRelation)
	if err != nil {
		return err
	}
	bookTagMap := helper.Map[entity.BookTagRelation, uint, []uint](tagRelation, func(item entity.BookTagRelation, result map[uint][]uint) {
		result[item.BookId] = append(result[item.BookId], item.TagId)
	})
	tagIds := helper.Iterate[entity.BookTagRelation, uint](tagRelation, func(tagRelation entity.BookTagRelation) uint {
		return tagRelation.TagId
	})
	var tags []entity.BookTag
	err = dao.BookTag.Ctx(ctx).WhereIn("id", tagIds).Scan(&tags)
	if err != nil {
		return err
	}
	tagMap := helper.Map[entity.BookTag, uint, string](tags, func(item entity.BookTag, result map[uint]string) {
		result[item.Id] = item.Name
	})
	helper.Each[v1.Book](returnBook, func(v *v1.Book) {
		if tagsIds, ok := bookTagMap[v.ID]; ok {
			v.Tags = helper.Iterate[uint, v1.Tag](tagsIds, func(u uint) v1.Tag {
				tag := v1.Tag{
					ID: u,
				}
				if tagName, ok := tagMap[u]; ok {
					tag.Name = tagName
				}

				return tag
			})
		}
	})

	return nil
}

func getSources(ctx context.Context, books []entity.Book, returnBook []*v1.Book) error {
	bookIds := helper.Iterate[entity.Book, uint](books, func(book entity.Book) uint {
		return book.Id
	})

	var sources []entity.BookSource
	err := dao.BookSource.Ctx(ctx).WhereIn("book_id", bookIds).
		Fields("id", "collect_web_id", "book_id", "url").
		OrderDesc("updated_at").
		Scan(&sources)
	if err != nil {
		return err
	}
	sourceMap := helper.Map[entity.BookSource, uint, []entity.BookSource](sources, func(item entity.BookSource, result map[uint][]entity.BookSource) {
		result[item.BookId] = append(result[item.BookId], item)
	})

	cwIds := helper.Iterate[entity.BookSource, uint](sources, func(source entity.BookSource) uint {
		return source.CollectWebId
	})
	var cws []entity.CollectWeb
	err = dao.CollectWeb.Ctx(ctx).WhereIn("id", cwIds).Scan(&cws)
	if err != nil {
		return err
	}
	cwMap := helper.Map[entity.CollectWeb, uint, entity.CollectWeb](cws, func(item entity.CollectWeb, result map[uint]entity.CollectWeb) {
		result[item.Id] = item
	})

	helper.Each(returnBook, func(v *v1.Book) {
		var sources = []v1.Source{}
		if bookSources, ok := sourceMap[v.ID]; ok {
			for _, bookSource := range bookSources {
				tmpDir, _, err := service.BookChapter().GetTmpChapterPath(ctx, int(bookSource.Id), 0, v.Title, "")
				if err != nil {
					continue
				}
				// 获取缓存路径
				isCache := false
				fp, err := os.Stat(tmpDir)
				if err == nil && fp.IsDir() {
					isCache = true
				}
				if cw, ok := cwMap[bookSource.CollectWebId]; ok {
					sources = append(sources, v1.Source{
						SourceId:   bookSource.Id,
						WebName:    cw.Name,
						RequestUrl: bookSource.Url,
						WebId:      bookSource.CollectWebId,
						Status:     cw.Status == collect_web.StatusTrue,
						Cache:      isCache,
					})
				}
			}
		}

		v.Sources = sources
	})

	return nil
}
