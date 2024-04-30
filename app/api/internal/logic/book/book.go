package book

import (
	"database/sql"
	"errors"
	"fmt"
	"github.com/gogf/gf/v2/errors/gerror"
	book2 "jwz_easy/app/api/internal/const/book"
	"jwz_easy/app/api/internal/const/collect_web"
	"slices"
	"strings"
	"time"

	model2 "github.com/sea-team/gofound/searcher/model"
	"golang.org/x/net/context"

	"jwz_easy/app/api/internal/composer/gofund"
	err2 "jwz_easy/app/api/internal/err"
	"jwz_easy/app/api/internal/global"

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
		if err != nil && !errors.Is(err, sql.ErrNoRows) {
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
		if err != nil && !errors.Is(err, sql.ErrNoRows) {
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
		if err != nil && !errors.Is(err, sql.ErrNoRows) {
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

func (s *sBook) Detail(ctx context.Context, input model.BookDetailInput) (*model.Book, error) {
	var (
		book         entity.Book
		author       entity.Author
		tagRelation  []entity.BookTagRelation
		tags         []entity.BookTag
		cateRelation []entity.BookCategoryRelation
		cates        []entity.Category
		sources      []entity.BookSource
		webs         []entity.CollectWeb
	)

	err := dao.Book.Ctx(ctx).Where("id = ?", input.ID).Scan(&book)
	if err != nil && !errors.Is(err, sql.ErrNoRows) {
		return nil, err
	}
	if book.Id == 0 {
		return nil, err2.RecordNotExistsErr
	}

	// 获取作者
	err = dao.Author.Ctx(ctx).Where("id=?", book.AuthorId).Scan(&author)

	// 获取分类
	if err == nil && !errors.Is(err, sql.ErrNoRows) {
		err = dao.BookCategoryRelation.Ctx(ctx).Where("book_id=?", book.Id).Scan(&cateRelation)
	}
	if err == nil && len(cateRelation) > 0 && !errors.Is(err, sql.ErrNoRows) {
		cateIds := make([]uint, len(cateRelation))
		for index, val := range cateRelation {
			cateIds[index] = val.Id
		}
		err = dao.Category.Ctx(ctx).WhereIn("id", cateIds).OrderAsc("pid").Scan(&cates)
	}

	// 获取标签
	if err == nil {
		err = dao.BookTagRelation.Ctx(ctx).Where("book_id = ?", book.Id).Scan(&tagRelation)
	}
	if err == nil && len(tagRelation) > 0 && !errors.Is(err, sql.ErrNoRows) {
		tagIds := make([]uint, len(tagRelation))
		for index, val := range tagRelation {
			tagIds[index] = val.TagId
		}
		err = dao.BookTag.Ctx(ctx).WhereIn("id", tagIds).Scan(&tags)
	}

	// 获取资源
	if err == nil && !errors.Is(err, sql.ErrNoRows) {
		err = dao.BookSource.Ctx(ctx).Where("book_id = ?", book.Id).Scan(&sources)
	}
	if err == nil && len(sources) > 0 && !errors.Is(err, sql.ErrNoRows) {
		var webIds []uint
		for _, val := range sources {
			webIds = append(webIds, val.CollectWebId)
		}
		err = dao.CollectWeb.Ctx(ctx).WhereIn("id", webIds).Scan(&webs)
	}
	if err != nil && !errors.Is(err, sql.ErrNoRows) {
		return nil, err
	}

	reTags := make([]model.BookTag, len(tags))
	reCates := make([]model.BookCate, len(cates))
	reSources := make([]model.Source, len(sources))

	if len(tags) > 0 {
		for index, tVal := range tags {
			reTags[index] = model.BookTag{
				Id:   tVal.Id,
				Name: tVal.Name,
			}
		}
	}

	if len(cates) > 0 {
		for index, cVal := range cates {
			reCates[index] = model.BookCate{
				ID:   cVal.Id,
				Name: cVal.Name,
			}
		}
	}

	if len(sources) > 0 {
		websMap := map[uint]entity.CollectWeb{}
		if len(webs) > 0 {
			for _, val := range webs {
				websMap[val.Id] = val
			}
		}
		for index, sVal := range sources {
			webName := ""
			var rule []byte
			if v, ok := websMap[sVal.CollectWebId]; ok {
				rule = []byte(v.Rule)
				webName = v.Name
			}
			var lastTime time.Time
			if sVal.LastUpdateAt != nil {
				lastTime = sVal.LastUpdateAt.Time
			}

			reSources[index] = model.Source{
				Id:              sVal.Id,
				Url:             sVal.Url,
				WebName:         webName,
				ChapterNumber:   sVal.ChapterNumber,
				LastUpdate:      lastTime,
				Rule:            rule,
				LastChapterName: sVal.LastChapterName,
			}
		}
	}

	return &model.Book{
		Id:          book.Id,
		Author:      author.Name,
		Title:       book.Title,
		Cover:       global.ImgDomain + book.Cover,
		Description: strings.TrimLeft(book.Description, "\n"),
		Tags:        reTags,
		Sources:     reSources,
		Cates:       reCates,
	}, nil
}

// ChaptersSource 获取章节目录
func (s *sBook) ChaptersSource(ctx context.Context, input model.BookChapterSourceIntput) (*model.BookChapterSourceOutput, error) {
	sourceId := input.BookSourceId

	var bookSource entity.BookSource
	err := dao.BookSource.Ctx(ctx).Where("id = ?", sourceId).Scan(&bookSource)
	if err != nil {
		return nil, gerror.Cause(err)
	}

	var book entity.Book
	err = dao.Book.Ctx(ctx).Where("id = ?", bookSource.BookId).Scan(&book)
	if err != nil {
		return nil, gerror.Cause(err)
	}

	var webCollect entity.CollectWeb
	err = dao.CollectWeb.Ctx(ctx).Where("id = ?", bookSource.CollectWebId).Scan(&webCollect)
	if err != nil {
		return nil, gerror.Cause(err)
	}
	if webCollect.Status != collect_web.StatusTrue {
		return nil, gerror.Cause(errors.New("current resource is disable！！"))
	}

	return &model.BookChapterSourceOutput{
		CustomRule: webCollect.CustomRules,
		Rule:       webCollect.Rule,
		Url:        bookSource.Url,
		Domain:     fmt.Sprintf("%s://%s", webCollect.Scheme, webCollect.Domain),
		BookId:     bookSource.BookId,
		Content:    bookSource.Content,
		IsProxy:    webCollect.IsUseProxy == collect_web.IsUseProxyTrue,
		IsFinsh: slices.Contains([]int{
			book2.FinishEnd,
			book2.FinishBreakUpdate,
		}, book.IsFinsh),
		LastCollect: bookSource.LastCollectAt.Time,
	}, nil
}

func (s *sBook) Delete(ctx context.Context, input model.BookDelInput) error {
	// TODO::删除书籍
	panic("TODO")
}
