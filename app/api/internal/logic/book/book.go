package book

import (
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"jwz_easy/app/api/internal/event"
	"jwz_easy/app/api/internal/model/do"
	"reflect"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/gogf/gf/v2/database/gdb"
	"github.com/gogf/gf/v2/os/gtime"

	"github.com/gogf/gf/v2/database/gredis"
	"github.com/gogf/gf/v2/errors/gerror"
	"github.com/gogf/gf/v2/frame/g"
	model2 "github.com/sea-team/gofound/searcher/model"
	"golang.org/x/net/context"

	book2 "jwz_easy/app/api/internal/const/book"
	"jwz_easy/app/api/internal/const/book_log"
	"jwz_easy/app/api/internal/const/collect_web"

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

const (
	cacheRankNew       = "rank:new"
	cacheRankRecommend = "rank:recommend"
	cacheRankUpdate    = "rank:update"
	cacheRankFinish    = "rank:finish"
)

func (s *sBook) List(ctx context.Context, input model.BookListInput) (*model.BookListOutput, error) {
	if input.Type != "" {
		switch input.Type {
		case "recommend": // 推荐
			return s.listWithRecommend(ctx, input)
		case "new": // 新书
			return s.listWithNew(ctx, input)
		case "finish": // 完结
			return s.listWithFinish(ctx, input)
		case "update":
			return s.listWithUpdate(ctx, input)
		}
	}
	if input.Keyword != "" && input.FilterType == 0 {
		// 添加检索数据
		return s.searchWithKeyWord(ctx, input)
	} else {
		return s.search(ctx, input)
	}
}

// listWithRecommend 获取推荐的书籍列表
func (s *sBook) listWithRecommend(ctx context.Context, input model.BookListInput) (*model.BookListOutput, error) {
	m := dao.BookRecommend.Ctx(ctx).
		OrderDesc("weight").
		Where("book_id in ?", dao.Book.Ctx(ctx).Fields("id"))

	if input.LastId > 0 {
		m = m.Where("book_id <= ?", input.LastId)
	}

	count, err := m.Count()
	if err != nil {
		return nil, gerror.Cause(err)
	}
	if count == 0 {
		return &model.BookListOutput{}, nil
	}

	recommendRecord, err := m.Fields("book_id").Page(input.Page, input.PageSize).All()
	if err != nil {
		return nil, gerror.Cause(err)
	}
	if recommendRecord.IsEmpty() {
		return &model.BookListOutput{}, nil
	}

	var recommendBooks []entity.BookRecommend
	err = recommendRecord.Structs(&recommendBooks)
	if err != nil {
		return nil, gerror.Cause(err)
	}
	var bookIds []uint
	for _, val := range recommendBooks {
		bookIds = append(bookIds, val.BookId)
	}
	booksRecord, err := dao.Book.Ctx(ctx).WhereIn("id", bookIds).All()
	if err != nil {
		return nil, gerror.Cause(err)
	}
	if booksRecord.IsEmpty() {
		return &model.BookListOutput{}, nil
	}
	var books []entity.Book
	err = booksRecord.Structs(&books)
	if err != nil {
		return nil, gerror.Cause(err)
	}
	reBooks, err := s.FormatBooks(ctx, books)

	return &model.BookListOutput{
		Books: reBooks,
		Count: count,
	}, gerror.Cause(err)
}

// listWithNew 获取新书列表
func (s *sBook) listWithNew(ctx context.Context, input model.BookListInput) (*model.BookListOutput, error) {
	m := dao.Book.Ctx(ctx).Where("add_at > ?", time.Now().Add(-30*24*time.Hour).Format(time.DateTime))
	if input.LastId > 0 {
		m = m.Where("id <= ?", input.LastId)
	}

	count, err := m.Count()
	if err != nil {
		return nil, gerror.Cause(err)
	}
	if count == 0 {
		return &model.BookListOutput{}, nil
	}

	var books []entity.Book

	err = m.OrderDesc("add_at").Page(input.Page, input.PageSize).Scan(&books)
	if err != nil {
		return nil, gerror.Cause(err)
	}

	var reBooks []model.Book
	if len(books) > 0 {
		reBooks, err = s.FormatBooks(ctx, books)
	}

	return &model.BookListOutput{
		Books: reBooks,
		Count: count,
	}, gerror.Cause(err)
}

func (s *sBook) listWithUpdate(ctx context.Context, input model.BookListInput) (*model.BookListOutput, error) {
	m := dao.Book.Ctx(ctx)
	if input.LastId > 0 {
		m = m.Where("id <= ?", input.LastId)
	}

	count, err := m.Count()
	if err != nil {
		return nil, gerror.Cause(err)
	}
	if count == 0 {
		return &model.BookListOutput{}, nil
	}

	var books []entity.Book

	err = m.OrderDesc("last_update_at").Page(input.Page, input.PageSize).Scan(&books)
	if err != nil {
		return nil, gerror.Cause(err)
	}

	var reBooks []model.Book
	if len(books) > 0 {
		reBooks, err = s.FormatBooks(ctx, books)
	}

	return &model.BookListOutput{
		Books: reBooks,
		Count: count,
	}, gerror.Cause(err)
}

// listWithFinish 获取完结书籍
func (s *sBook) listWithFinish(ctx context.Context, input model.BookListInput) (*model.BookListOutput, error) {
	m := dao.Book.Ctx(ctx).Where("is_finsh", book2.FinishEnd)

	if input.LastId > 0 {
		m = m.Where("id <= ?", input.LastId)
	}

	count, err := m.Count()
	if err != nil {
		return nil, gerror.Cause(err)
	}
	if count == 0 {
		return &model.BookListOutput{}, nil
	}

	var books []entity.Book
	err = m.OrderDesc("id").Page(input.Page, input.PageSize).Scan(&books)
	if err != nil {
		return nil, gerror.Cause(err)
	}

	var reBooks []model.Book
	if len(books) > 0 {
		reBooks, err = s.FormatBooks(ctx, books)
	}

	return &model.BookListOutput{
		Books: reBooks,
		Count: count,
	}, gerror.Cause(err)
}

func (s *sBook) searchWithKeyWord(ctx context.Context, input model.BookListInput) (*model.BookListOutput, error) {
	goFund := global.ComposerGoFund
	result, err := goFund.Query(ctx, "book", gofund.SearchInput{
		Order: "desc",
		Query: input.Keyword,
		Page:  input.Page,
		Limit: input.PageSize,
		Highlight: &model2.Highlight{
			PreTag:  "<high class='keyword'>",
			PostTag: "</high>",
		},
	})
	if err != nil {
		return nil, err
	}

	var books []model.Book
	for _, val := range result.Documents {
		author := val.Document["author_name"].(string)
		name := val.Text
		descprition := val.Document["desc"].(string)
		cover := val.Document["cover"].(string)
		tagByte := val.Document["tag"].(string)
		var tags []model.BookTag
		err := json.Unmarshal([]byte(tagByte), &tags)
		if err != nil {
			return nil, gerror.Cause(err)
		}
		cateByte := val.Document["cates"].(string)
		var cates []model.BookCate
		err = json.Unmarshal([]byte(cateByte), &cates)
		if err != nil {
			return nil, gerror.Cause(err)
		}

		books = append(books, model.Book{
			Id:          uint(val.Id),
			Author:      author,
			Title:       name,
			Description: descprition,
			Cover:       cover,
			Tags:        tags,
			Cates:       cates,
		})
	}

	return &model.BookListOutput{
		Books: books,
		Count: result.Total,
	}, nil
}

func (s *sBook) search(ctx context.Context, input model.BookListInput) (*model.BookListOutput, error) {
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

	if input.AuthorId > 0 {
		bookDao = bookDao.Where("author_id = ?", input.AuthorId)
	}

	if input.Keyword != "" {
		bookDao = bookDao.WhereLike("title", "%"+input.Keyword+"%")
	}

	if len(input.Ids) > 0 {
		bookDao = bookDao.WhereIn("id", input.Ids)
	}

	count, err := bookDao.Count()
	if err != nil {
		return nil, err
	}
	var books []model.Book
	if count > 0 {
		var eBooks []entity.Book
		err = bookDao.Page(input.Page, input.PageSize).OrderDesc("id").Scan(&eBooks)
		if err != nil && !errors.Is(err, sql.ErrNoRows) {
			return nil, gerror.Cause(err)
		}
		books, err = s.FormatBooks(ctx, eBooks)
	}

	return &model.BookListOutput{
		Count: count,
		Books: books,
	}, gerror.Cause(err)
}

func (s *sBook) FormatBooks(ctx context.Context, eBooks []entity.Book) ([]model.Book, error) {
	var (
		authorIds []uint
		bookIds   []uint
		books     []model.Book
	)
	for _, eBook := range eBooks {
		authorIds = append(authorIds, eBook.AuthorId)
		bookIds = append(bookIds, eBook.Id)
	}

	var (
		tagsRelation []entity.BookTagRelation
	)

	// 获取标签数据
	err := dao.BookTagRelation.Ctx(ctx).WhereIn("book_id", bookIds).Scan(&tagsRelation)
	if err != nil && !errors.Is(err, sql.ErrNoRows) {
		return nil, gerror.Cause(err)
	}
	bookTagMap := map[uint][]entity.BookTag{}
	if len(tagsRelation) > 0 {
		var tagIds []uint
		for _, val := range tagsRelation {
			tagIds = append(tagIds, val.TagId)
		}

		var tags []entity.BookTag
		err = dao.BookTag.Ctx(ctx).WhereIn("id", tagIds).Scan(&tags)
		if err != nil && !errors.Is(err, sql.ErrNoRows) {
			return nil, gerror.Cause(err)
		}

		if len(tags) > 0 {
			tagMap := map[uint]entity.BookTag{}
			for _, val := range tags {
				tagMap[val.Id] = val
			}

			for _, val := range tagsRelation {
				if tag, ok := tagMap[val.TagId]; ok {
					bookTagMap[val.BookId] = append(bookTagMap[val.BookId], tag)
				}
			}
		}
	}

	// 获取分类数据
	cateRelation := []entity.BookCategoryRelation{}
	err = dao.BookCategoryRelation.Ctx(ctx).WhereIn("book_id", bookIds).Scan(&cateRelation)
	if err != nil && !errors.Is(err, sql.ErrNoRows) {
		return nil, gerror.Cause(err)
	}
	bookCateMap := map[uint][]entity.Category{}
	if len(cateRelation) > 0 {
		var cateIds []uint
		for _, val := range cateRelation {
			cateIds = append(cateIds, val.CategoryId)
		}
		var categorys []entity.Category
		err = dao.Category.Ctx(ctx).WhereIn("id", cateIds).Scan(&categorys)
		if err != nil && !errors.Is(err, sql.ErrNoRows) {
			return nil, gerror.Cause(err)
		}
		if len(categorys) > 0 {
			cateMap := map[uint]entity.Category{}
			for _, val := range categorys {
				cateMap[val.Id] = val
			}
			for _, val := range cateRelation {
				if cate, ok := cateMap[val.CategoryId]; ok {
					bookCateMap[val.BookId] = append(bookCateMap[val.BookId], cate)
				}
			}
		}
	}

	if err != nil && !errors.Is(err, sql.ErrNoRows) {
		return nil, gerror.Cause(err)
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
		if authorName, ok := authors[eBook.AuthorId]; ok {
			authorStr = authorName
		}
		tags := []model.BookTag{}
		cates := []model.BookCate{}
		if bookTags, ok := bookTagMap[eBook.Id]; ok && len(bookTags) > 0 {
			for _, val := range bookTags {
				tags = append(tags, model.BookTag{
					Id:   val.Id,
					Name: val.Name,
				})
			}
		}
		if bookCates, ok := bookCateMap[eBook.Id]; ok && len(bookCates) > 0 {
			for _, val := range bookCates {
				cates = append(cates, model.BookCate{
					ID:   val.Id,
					Name: val.Name,
				})
			}
		}
		books = append(books, model.Book{
			Id:          eBook.Id,
			Author:      authorStr,
			AuthorId:    eBook.AuthorId,
			Title:       eBook.Title,
			Cover:       eBook.Cover,
			Description: eBook.Description,
			Tags:        tags,
			Cates:       cates,
		})
	}

	return books, nil
}

func (s *sBook) Detail(ctx context.Context, input model.BookDetailInput) (*model.Book, error) {
	var (
		book         entity.Book
		author       entity.Author
		tagRelation  []entity.BookTagRelation
		tags         []entity.BookTag
		cateRelation []entity.BookCategoryRelation
		cates        []entity.Category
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

	reTags := make([]model.BookTag, len(tags))
	reCates := make([]model.BookCate, len(cates))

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

	return &model.Book{
		Id:          book.Id,
		Author:      author.Name,
		Title:       book.Title,
		Cover:       global.ImgDomain + book.Cover,
		Description: strings.TrimLeft(book.Description, "\n"),
		Tags:        reTags,
		Cates:       reCates,
		IsFinish: slices.Contains([]int{
			book2.FinishEnd,
			book2.FinishBreakUpdate,
		}, book.IsFinsh),
		Status:           book.IsFinsh,
		LastBookSourceId: book.LastBookSourceId,
		LastUpdate:       book.LastUpdateAt,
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
		LastUpdate:  bookSource.LastUpdateAt,
	}, nil
}

// CacheRankWithNew 缓存新书排行榜
func (s *sBook) CacheRankWithNew(ctx context.Context, input model.CacheRankInput) (*model.CacheRankOutput, error) {
	var bookLogs []entity.BookLog
	// 获取新书列表
	err := dao.BookLog.Ctx(ctx).
		Where("source = ?", book_log.SourceForeign).
		Where("book_id in ?", dao.Book.Ctx(ctx).Where("add_at >= ?", time.Now().Add(-30*24*time.Hour).Format(time.DateTime)).Fields("id")).
		Fields("book_id", "pv").
		OrderDesc("pv").
		Limit(200).Scan(&bookLogs)
	if err != nil && !errors.Is(err, sql.ErrNoRows) {
		return nil, gerror.Cause(err)
	}

	return s.cacheRank(ctx, model.CacheRankInput{
		CacheKey: cacheRankNew,
		BookLogs: bookLogs,
	})
}

// CacheRankWithUpdate 缓存更新排行榜
func (s *sBook) CacheRankWithUpdate(ctx context.Context, input model.CacheRankInput) (*model.CacheRankOutput, error) {
	var bookLogs []entity.BookLog
	err := dao.BookLog.Ctx(ctx).
		Where("book_id in ?", dao.Book.Ctx(ctx).Where("last_update_at > ?", time.Now().Add(-24*time.Hour).Format(time.DateTime)).Fields("id")).
		Limit(200).
		OrderDesc("pv").
		Scan(&bookLogs)
	if err != nil && !errors.Is(err, sql.ErrNoRows) {
		return nil, gerror.Cause(err)
	}

	return s.cacheRank(ctx, model.CacheRankInput{
		CacheKey: cacheRankUpdate,
		BookLogs: bookLogs,
	})
}

// CacheRankWithRecommend 缓存推荐数据
func (s *sBook) CacheRankWithRecommend(ctx context.Context, input model.CacheRankInput) (*model.CacheRankOutput, error) {
	var bookLogs []entity.BookLog
	err := dao.BookLog.Ctx(ctx).
		Where("book_id in ?", dao.BookRecommend.Ctx(ctx).Fields("book_id")).
		Limit(200).
		OrderDesc("pv").
		Scan(&bookLogs)
	if err != nil && !errors.Is(err, sql.ErrNoRows) {
		return nil, gerror.Cause(err)
	}

	return s.cacheRank(ctx, model.CacheRankInput{
		CacheKey: cacheRankRecommend,
		BookLogs: bookLogs,
	})
}

// CacheRankWithFinish 缓存完本数据
func (s *sBook) CacheRankWithFinish(ctx context.Context, input model.CacheRankInput) (*model.CacheRankOutput, error) {
	var bookLogs []entity.BookLog
	err := dao.BookLog.Ctx(ctx).
		Where("book_id in ?", dao.Book.Ctx(ctx).Where("is_finsh = ?", book2.FinishEnd).Fields("id")).
		Limit(200).
		OrderDesc("pv").
		Scan(&bookLogs)
	if err != nil && !errors.Is(err, sql.ErrNoRows) {
		return nil, gerror.Cause(err)
	}

	return s.cacheRank(ctx, model.CacheRankInput{
		CacheKey: cacheRankFinish,
		BookLogs: bookLogs,
	})
}

func (s *sBook) cacheRank(ctx context.Context, input model.CacheRankInput) (*model.CacheRankOutput, error) {
	bookLogs := input.BookLogs
	key := input.CacheKey

	if len(bookLogs) > 0 {

		var members []gredis.ZAddMember

		for _, val := range bookLogs {
			members = append(members, gredis.ZAddMember{
				Score:  float64(val.Pv),
				Member: val.BookId,
			})
		}

		option := gredis.ZAddOption{}
		if len(members) > 1 {
			_, err := g.Redis().ZAdd(ctx, key, &option, members[0], members[1:]...)
			if err != nil {
				return nil, gerror.Cause(err)
			}
		} else {
			_, err := g.Redis().ZAdd(ctx, key, &option, members[0])
			if err != nil {
				return nil, gerror.Cause(err)
			}
		}

	}

	return nil, nil
}

// RankList 排行榜
func (s *sBook) RankList(ctx context.Context, input model.RankInput) (*model.RankOutput, error) {
	bookIds, count, err := s.rankFromCache(ctx, input)
	if err != nil {
		return nil, gerror.Cause(err)
	}

	if len(bookIds) == 0 {
		return &model.RankOutput{}, nil
	}
	var books []entity.Book

	ids := []string{}
	sort := "case id"

	for index, id := range bookIds {
		ids = append(ids, strconv.Itoa(id))
		sort = fmt.Sprintf("%s when %d then %d", sort, id, index)
	}
	sqlStr := fmt.Sprintf("select * from book where id in (%s) and deleted_at is null order by %s end", strings.Join(ids, ","), sort)

	record, err := g.DB().GetAll(ctx, sqlStr)
	if err != nil {
		return nil, gerror.Cause(err)
	}
	err = record.Structs(&books)
	if err != nil && !errors.Is(err, sql.ErrNoRows) {
		return nil, gerror.Cause(err)
	}

	reBooks, err := s.FormatBooks(ctx, books)

	return &model.RankOutput{
		Count: count,
		Books: reBooks,
	}, gerror.Cause(err)
}

func (s *sBook) rankFromCache(ctx context.Context, input model.RankInput) ([]int, int, error) {
	gVar, err := g.Redis().ZRevRange(ctx, input.Type, 0, -1)
	if err != nil {
		return nil, 0, gerror.Cause(err)
	}

	var bookIds []int
	err = gVar.Scan(&bookIds)
	if err != nil {
		return nil, 0, gerror.Cause(err)
	}

	count := len(bookIds)
	start := (input.Page - 1) * input.PageSize
	end := start + input.PageSize
	if start > count {
		return nil, count, nil
	}
	if end > count {
		end = count
	}
	bookIds = bookIds[start:end]

	return bookIds, count, nil
}

func (s *sBook) UpdateWithId(ctx context.Context, input model.BookUpdateInput) error {
	up := do.Book{
		LastBookSourceId: input.BookSourceId,
	}
	_, err := dao.Book.Ctx(ctx).Where("id = ?", input.Id).Update(up)

	return gerror.Cause(err)
}

func (s *sBook) Delete(ctx context.Context, input model.BookDelInput) error {
	// TODO::删除书籍
	panic("TODO")
}

func (s *sBook) Save(ctx context.Context, input model.BookSaveInput) error {
	var saveBookId int
	err := g.DB().Transaction(ctx, func(ctx context.Context, tx gdb.TX) error {
		// 保存作者
		var author entity.Author
		err := dao.Author.Ctx(ctx).Where("name = ?", input.Author).Scan(&author)
		if errors.Is(err, sql.ErrNoRows) {
			var authorId int64
			authorId, err = dao.Author.Ctx(ctx).InsertAndGetId(do.Author{
				Name: input.Author,
			})
			if err != nil {
				return gerror.Cause(err)
			}
			author = entity.Author{
				Id: uint(authorId),
			}
		}
		if err != nil {
			return gerror.Cause(err)
		}

		// 保存书籍
		var book entity.Book
		err = dao.Book.Ctx(ctx).Where("title = ? and author_id = ?", input.Name, author.Id).Scan(&book)
		if errors.Is(err, sql.ErrNoRows) {
			var bookId int64
			bookId, err = dao.Book.Ctx(ctx).InsertAndGetId(do.Book{
				AuthorId:      author.Id,
				Title:         input.Name,
				Description:   input.Description,
				Cover:         input.Cover,
				IsFinsh:       time.Now().Sub(input.LastUpdated) > time.Hour*24*30,
				LastUpdateAt:  gtime.New(input.LastUpdated),
				AddAt:         gtime.Now(),
				CollectWebIds: []int{input.CollectWebId},
			})
			if err != nil {
				return gerror.Cause(err)
			}
			book = entity.Book{
				Id: uint(bookId),
			}
		} else if !reflect.ValueOf(book).IsZero() {
			var collectWebIds []int
			err = json.Unmarshal([]byte(book.CollectWebIds), &collectWebIds)
			if err != nil {
				return gerror.Cause(err)
			}
			if !slices.Contains[[]int, int](collectWebIds, input.CollectWebId) {
				collectWebIds = append(collectWebIds, input.CollectWebId)
			}
			_, err = dao.Book.Ctx(ctx).Where("title = ? and author_id = ?", input.Name, author.Id).Update(do.Book{
				Description:   input.Description,
				Cover:         input.Cover,
				IsFinsh:       time.Now().Sub(input.LastUpdated) > time.Hour*24*30,
				LastUpdateAt:  gtime.New(input.LastUpdated),
				CollectWebIds: collectWebIds,
			})
		}
		if err != nil {
			return gerror.Cause(err)
		}
		saveBookId = int(book.Id)

		// 获取分类
		cateMap := map[uint]string{}
		var cateIds []uint
		for _, cateVal := range input.Category {
			var category entity.Category
			err := dao.Category.Ctx(ctx).Cache(gdb.CacheOption{
				Name:     fmt.Sprintf("category:%s", cateVal),
				Duration: time.Hour * 3,
			}).Where("name = ?", input.Category).Scan(&category)
			if errors.Is(err, sql.ErrNoRows) {
				var categoryId int64
				categoryId, err = dao.Category.Ctx(ctx).InsertAndGetId(do.Category{
					Name: cateVal,
				})
				if err != nil {
					return gerror.Cause(err)
				}
				category = entity.Category{
					Id: uint(categoryId),
				}
			}
			if err != nil {
				return gerror.Cause(err)
			}
			cateMap[category.Id] = cateVal
			cateIds = append(cateIds, category.Id)
		}

		// 获取分类关联
		if len(cateIds) > 0 {
			var categoryRelation []entity.BookCategoryRelation
			err = dao.BookCategoryRelation.Ctx(ctx).Where("book_id = ?", book.Id).Scan(&categoryRelation)
			if err != nil {
				return gerror.Cause(err)
			}

			var alreadyRelationIds []uint
			if categoryRelation != nil {
				for _, val := range categoryRelation {
					alreadyRelationIds = append(alreadyRelationIds, val.CategoryId)
				}
			}

			var insertCategoryRelation []do.BookCategoryRelation
			for _, cateId := range cateIds {
				if !slices.Contains(alreadyRelationIds, cateId) {
					insertCategoryRelation = append(insertCategoryRelation, do.BookCategoryRelation{
						BookId:     book.Id,
						CategoryId: cateId,
					})
				}
			}

			if len(insertCategoryRelation) > 0 {
				_, err = dao.BookCategoryRelation.Ctx(ctx).Insert(insertCategoryRelation)
				if err != nil {
					return gerror.Cause(err)
				}
			}
		}

		// 保存源
		var bookSource entity.BookSource
		err = dao.BookSource.Ctx(ctx).Where("book_id = ? and collect_web_id = ?", book.Id, input.CollectWebId).Scan(&bookSource)
		chapterLen := len(input.Chapters)
		if errors.Is(err, sql.ErrNoRows) {
			var bookSourceId int64
			bookSourceId, err = dao.BookSource.Ctx(ctx).InsertAndGetId(do.BookSource{
				BookId:          book.Id,
				CollectWebId:    input.CollectWebId,
				Url:             input.CollectUrl,
				LastUpdateAt:    gtime.New(input.LastUpdated),
				LastCollectAt:   gtime.Now(),
				Content:         input.Body,
				ChapterNumber:   chapterLen,
				LastChapterName: input.Chapters[chapterLen-1].Name,
				LastIndex:       chapterLen,
			})
			if err != nil {
				return gerror.Cause(err)
			}
			bookSource = entity.BookSource{
				Id: uint(bookSourceId),
			}
		} else if !reflect.ValueOf(bookSource).IsZero() {
			_, err = dao.BookSource.Ctx(ctx).Where("book_id = ? and collect_web_id = ?", book.Id, input.CollectWebId).Update(do.BookSource{
				Url:           input.CollectUrl,
				LastUpdateAt:  gtime.New(input.LastUpdated),
				LastCollectAt: gtime.Now(),
				Content:       input.Body,
				LastIndex:     chapterLen,
			})
		}

		return gerror.Cause(err)
	})

	if err == nil {
		err = global.Event.Process(context.TODO(), event.BookSaveEvent, event.BookSavePayload{
			BookId: saveBookId,
		}, false)
	}

	return gerror.Cause(err)
}
