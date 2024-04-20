package book

import (
	"github.com/go-ego/gse"
	"golang.org/x/net/context"
	"jwz_easy/app/api/internal/dao"
	"jwz_easy/app/api/internal/model"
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

	if input.CategoryId > 0 {

	}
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

	bookDao = bookDao.Limit(input.Limit)

	return model.BookListOutput{}, nil
}

func splitWord() {
	seg := gse.Segmenter{}
	newGse, _ := gse.New("zh,testdata/test_dict3.txt", "alpha")
	seg.LoadDict()

	segNew, _ = gse.New("zh,testdata/test_dict3.txt", "alpha")
}

func (s *sBook) Delete(ctx context.Context, input model.BookDelInput) error {
	panic("")
}
