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

func (s *sBook) List(ctx context.Context, input model.BookListInput) (model.BookListOutput, error) {

	bookDao := dao.Book.Ctx(ctx)

	if input.LastId > 0 {
		bookDao = bookDao.Where("id >= ?", input.LastId)
	}

	if input.TagId > 0 {
		bookDao = bookDao.Where("id in (?)", dao.BookTagRelation.Ctx(ctx).Where("tag_id = ?", input.TagId).Fields("book_id"))
	}

	if input.CategoryId > 0 {
		bookDao = bookDao.Where("id in (?)", dao.BookCategoryRelation.Ctx(ctx).Where("category_id = ?", input.CategoryId).Fields("book_id"))
	}

	var books []model.Book
	count, err := bookDao.Count()
	if err == nil {
		if count > 0 && input.LastId <= count {
			var eBooks []entity.Book
			err := bookDao.Limit(input.Limit).Fields().Scan(&eBooks)
			if err == nil {
				var authorIds []uint
				for _, eBook := range eBooks {
					authorIds = append(authorIds, eBook.AuthorId)
				}
			}
		}
	}

	return model.BookListOutput{
		Count: count,
		Books: books,
	}, err
}

func (s *sBook) Delete(ctx context.Context, input model.BookDelInput) error {
	// TODO::删除书籍
	panic("TODO")
}
