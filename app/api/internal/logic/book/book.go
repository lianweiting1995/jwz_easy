package book

import (
	"golang.org/x/net/context"

	"jwz_easy/app/api/internal/dao"
	"jwz_easy/app/api/internal/model"
	"jwz_easy/app/api/internal/model/entity"
	"jwz_easy/app/api/internal/service"
)

func init() {
	service.RegisterBook(New())
}

func New() service.IBook {
	return &sBook{}
}

type sBook struct {
}

func (s *sBook) List(ctx context.Context, input model.BookListInput) (*model.BookListOutput, error) {

	bookDao := dao.Book.Ctx(ctx)

	if input.LastId > 0 {
		bookDao = bookDao.Where("id < ?", input.LastId)
	}

	if input.TagId > 0 {
		bookDao = bookDao.Where("id in (?)", dao.BookTagRelation.Ctx(ctx).Where("tag_id = ?", input.TagId).Fields("book_id"))
	}

	if input.CategoryId > 0 {
		bookDao = bookDao.Where("id in (?)", dao.BookCategoryRelation.Ctx(ctx).Where("category_id = ?", input.CategoryId).Fields("book_id"))
	}

	count, err := bookDao.Count()
	if err != nil {
		return nil, err
	}
	var books []model.Book
	if count > 0 && input.LastId <= count {
		var eBooks []entity.Book
		err := bookDao.Limit(input.Limit).Fields().Scan(&eBooks)
		if err != nil {
			return nil, err
		}
		var authorIds []uint
		for _, eBook := range eBooks {
			authorIds = append(authorIds, eBook.AuthorId)
		}
		var author []entity.Author
		err = dao.Author.Ctx(ctx).WhereIn("id", authorIds).Scan(&author)
		if err != nil {
			return nil, err
		}
		var authors map[uint]string
		for _, val := range author {
			authors[val.Id] = val.Name
		}
		for _, eBook := range eBooks {
			var authorStr string
			if a, ok := authors[eBook.AuthorId]; ok {
				authorStr = a
			}
			books = append(books, model.Book{
				Id:          eBook.Id,
				Author:      authorStr,
				Title:       eBook.Title,
				Cover:       eBook.Cover,
				Description: eBook.Description,
			})
		}
	}

	return &model.BookListOutput{
		Count: count,
		Books: books,
	}, err
}

func (s *sBook) Delete(ctx context.Context, input model.BookDelInput) error {
	// TODO::删除书籍
	panic("TODO")
}
