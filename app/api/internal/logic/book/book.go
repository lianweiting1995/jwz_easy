package book

import (
	model2 "github.com/sea-team/gofound/searcher/model"
	"golang.org/x/net/context"
	"jwz_easy/app/api/internal/composer/gofund"
	"jwz_easy/app/api/internal/global"
	"strings"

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
	if input.Keyword != "" {
		return searchWithKeyWord(ctx, input)
	} else {
		return search(ctx, input)
	}
}

func searchWithKeyWord(ctx context.Context, input model.BookListInput) (*model.BookListOutput, error) {
	goFund := global.ComposerGoFund
	result, err := goFund.Query(ctx, "book", gofund.SearchInput{
		Order: "desc",
		Query: input.Keyword,
		Page:  input.Page,
		Limit: input.PageSize,
		Highlight: &model2.Highlight{
			PreTag:  "<high>",
			PostTag: "</high>",
		},
	})
	if err != nil {
		return nil, err
	}
	var books []model.Book
	for _, val := range result.Documents {
		// 切割数据出来
		bookInfo := strings.Split(val.Text, "+")
		author := bookInfo[0]
		name := bookInfo[1]
		var (
			descprition string
			tags        []model.BookTag
			cover       string
		)
		if len(bookInfo) > 3 {
			descprition = strings.Join(bookInfo[2:], "+")
		} else {
			descprition = bookInfo[2]
		}

		if c, ok := val.Document["cover"]; ok {
			cover = c.(string)
		}

		if t, ok := val.Document["tags"]; ok {
			for _, tVal := range t.([]string) {
				tags = append(tags, model.BookTag{
					Name: tVal,
				})
			}
		}

		books = append(books, model.Book{
			Id:          uint(val.Id),
			Author:      author,
			Title:       name,
			Description: descprition,
			Cover:       cover,
			Tags:        tags,
		})
	}

	return &model.BookListOutput{
		Books: books,
		Count: result.Total,
	}, nil
}

func search(ctx context.Context, input model.BookListInput) (*model.BookListOutput, error) {
	bookDao := dao.Book.Ctx(ctx)

	if input.LastId > 0 {
		bookDao = bookDao.Where("id < ?", input.LastId)
	}

	if input.TagId > 0 {
		bookDao = bookDao.Where("id in ?", dao.BookTagRelation.Ctx(ctx).Where("tag_id = ?", input.TagId).Fields("book_id"))
	}

	if input.CategoryId > 0 {
		bookDao = bookDao.Where("id in ?", dao.BookCategoryRelation.Ctx(ctx).Where("category_id = ?", input.CategoryId).Fields("book_id"))
	}

	count, err := bookDao.Count()
	if err != nil {
		return nil, err
	}
	var books []model.Book
	if count > 0 && input.LastId <= count {
		var eBooks []entity.Book
		err := bookDao.Page((input.Page-1)*input.PageSize, input.PageSize).OrderDesc("id").Scan(&eBooks)
		if err != nil {
			return nil, err
		}
		var (
			authorIds []uint
			bookIds   []uint
		)
		for _, eBook := range eBooks {
			authorIds = append(authorIds, eBook.AuthorId)
			bookIds = append(bookIds, eBook.Id)
		}

		// 获取标签数据
		var tags []entity.BookTag
		err = dao.BookTag.Ctx(ctx).Where("id in ?", dao.BookTagRelation.Ctx(ctx).WhereIn("book_id", bookIds).Fields("tag_id")).Scan(&tags)
		if err != nil {
			return nil, err
		}
		var bookTag []model.BookTag
		for _, val := range tags {
			bookTag = append(bookTag, model.BookTag{
				Name: val.Name,
			})
		}

		var author []entity.Author
		err = dao.Author.Ctx(ctx).WhereIn("id", authorIds).Scan(&author)
		if err != nil {
			return nil, err
		}
		authors := map[uint]string{}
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
				Tags:        bookTag,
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
