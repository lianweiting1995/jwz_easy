package book

import (
	"bytes"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"jwz_easy/app/api/internal/composer/storage"
	"jwz_easy/app/api/internal/event"
	"jwz_easy/app/api/internal/model/do"
	"net/url"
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
			if input.LastUpdateAt == "" {
				input.LastUpdateAt = time.Now().Format(time.DateTime)
			}
			return s.listWithFinish(ctx, input)
		case "update":
			if input.LastUpdateAt == "" {
				input.LastUpdateAt = time.Now().Format(time.DateTime)
			}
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

// listWithBookSource
func (s *sBook) listWithBookSource(ctx context.Context, fn ...func(g *gdb.Model) *gdb.Model) (*gdb.Model, error) {
	//collectIds, err := service.CollectWeb().GetShowCollectWebIds(ctx)
	//if err != nil {
	//	return nil, gerror.Cause(err)
	//}
	//m := dao.Book.Ctx(ctx).WhereIn("id", dao.BookSource.Ctx(ctx).Fields("book_id").WhereIn("collect_web_id", collectIds))
	m := dao.Book.Ctx(ctx).Fields("id", "author_id", "collect_book_id", "last_book_source_id",
		"title", "user_collect_number", "description", "cover", "cover_path", "is_finish", "add_at", "last_update_at",
		"chapter_number", "last_chapter_name", "created_at", "updated_at")
	for _, fnVal := range fn {
		m = fnVal(m)
	}

	return m, nil
}

// listWithRecommend 获取推荐的书籍列表
func (s *sBook) listWithRecommend(ctx context.Context, input model.BookListInput) (*model.BookListOutput, error) {
	m, err := s.listWithBookSource(ctx, func(g *gdb.Model) *gdb.Model {
		g = g.WhereIn("id", dao.BookRecommend.Ctx(ctx).Fields("book_id"))
		return g
	})
	if input.LastUpdateAt != "" {
		m = m.Where("last_update_at < ?", input.LastUpdateAt)
	}
	var books []entity.Book
	err = m.Limit(input.PageSize).Scan(&books)
	if err != nil {
		return nil, gerror.Cause(err)
	}
	reBooks, err := s.FormatBooks(ctx, books)

	return &model.BookListOutput{
		Books: reBooks,
	}, gerror.Cause(err)
}

// listWithNew 获取新书列表
func (s *sBook) listWithNew(ctx context.Context, input model.BookListInput) (*model.BookListOutput, error) {
	m, err := s.listWithBookSource(ctx)
	if err != nil {
		return nil, gerror.Cause(err)
	}
	if input.AddAt != "" {
		m = m.Where("add_at < ?", input.AddAt)
	}
	var books []entity.Book
	err = m.Fields("*").
		Where("add_at > ?", time.Now().Add(-30*24*time.Hour).Format(time.DateTime)).
		OrderDesc("add_at").
		Limit(input.PageSize).
		Scan(&books)
	if err != nil {
		return nil, gerror.Cause(err)
	}

	var reBooks []model.Book
	if len(books) > 0 {
		reBooks, err = s.FormatBooks(ctx, books)
	}

	return &model.BookListOutput{
		Books: reBooks,
	}, gerror.Cause(err)
}

// listWithUpdate 更新列表
func (s *sBook) listWithUpdate(ctx context.Context, input model.BookListInput) (*model.BookListOutput, error) {
	m, err := s.listWithBookSource(ctx)
	if err != nil {
		return nil, gerror.Cause(err)
	}
	if input.LastUpdateAt != "" {
		m = m.Where("last_update_at < ?", input.LastUpdateAt)
	}
	var books []entity.Book
	err = m.OrderDesc("last_update_at").
		Limit(input.PageSize).
		Scan(&books)
	if err != nil {
		return nil, gerror.Cause(err)
	}

	var reBooks []model.Book
	if len(books) > 0 {
		reBooks, err = s.FormatBooks(ctx, books)
	}
	return &model.BookListOutput{
		Books: reBooks,
	}, gerror.Cause(err)
}

// listWithFinish 获取完结书籍
func (s *sBook) listWithFinish(ctx context.Context, input model.BookListInput) (*model.BookListOutput, error) {
	m, err := s.listWithBookSource(ctx)
	if err != nil {
		return nil, gerror.Cause(err)
	}
	if input.LastUpdateAt != "" {
		m = m.WhereLT("last_update_at", input.LastUpdateAt)
	}
	var books []entity.Book
	err = m.Where("is_finish", book2.FinishEnd).
		Limit(input.PageSize).
		OrderDesc("last_update_at").
		Scan(&books)
	if err != nil {
		return nil, gerror.Cause(err)
	}
	var reBooks []model.Book
	if len(books) > 0 {
		reBooks, err = s.FormatBooks(ctx, books)
	}

	return &model.BookListOutput{
		Books: reBooks,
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
			PreTag:  "<span class='keyword'>",
			PostTag: "</span>",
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
	m, err := s.listWithBookSource(ctx, func(g *gdb.Model) *gdb.Model {
		if input.TagId > 0 {
			g = g.Where("id in ?", dao.BookTagRelation.Ctx(ctx).Where("tag_id = ?", input.TagId).Fields("book_id"))
		}

		if input.CategoryId > 0 {
			g = g.Where("id in ?", dao.BookCategoryRelation.Ctx(ctx).Where("category_id = ?", input.CategoryId).Fields("book_id"))
		}

		if input.AuthorId > 0 {
			g = g.Where("author_id = ?", input.AuthorId)
		}

		if input.Keyword != "" {
			g = g.WhereLike("title", input.Keyword+"%")
		}

		if len(input.Ids) > 0 {
			g = g.WhereIn("id", input.Ids)
		}

		if input.LastUpdateAt != "" {
			g = g.Where("last_update_at < ?", input.LastUpdateAt)
		}

		return g.Limit(input.PageSize).OrderDesc("last_update_at")
	})
	if err != nil {
		return nil, gerror.Cause(err)
	}

	var books []model.Book
	var eBooks []entity.Book
	err = m.Scan(&eBooks)
	if err != nil && !errors.Is(err, sql.ErrNoRows) {
		return nil, gerror.Cause(err)
	}
	books, err = s.FormatBooks(ctx, eBooks)

	return &model.BookListOutput{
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
			LastUpdate:  eBook.LastUpdateAt,
			AddAt:       eBook.AddAt,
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
		Cover:       s.GetCover(ctx, book),
		Description: strings.TrimLeft(book.Description, "\n"),
		Tags:        reTags,
		Cates:       reCates,
		IsFinish: slices.Contains([]int{
			book2.FinishEnd,
			book2.FinishBreakUpdate,
		}, book.IsFinish),
		Status:           book.IsFinish,
		LastBookSourceId: book.LastBookSourceId,
		LastUpdate:       book.LastUpdateAt,
		AddAt:            book.AddAt,
		LastChapter:      book.LastChapterName,
		CreatedAt:        book.CreatedAt,
	}, nil
}

// GetCover 获取封面
func (s *sBook) GetCover(ctx context.Context, book entity.Book) string {
	cover := book.Cover
	if book.CoverPath != "" {
		cover = g.Cfg().MustGet(ctx, "book.cover_path").String()
		domain := g.Cfg().MustGet(ctx, "book.cover_domain").String()
		cover = fmt.Sprintf("%s%s", domain, cover)
	}

	return cover
}

// DetailWithCache 从缓存中获取详情
func (s *sBook) DetailWithCache(ctx context.Context, input model.BookDetailInput, refresh bool) (*model.Book, error) {
	var (
		bookOutput *model.Book
		err        error
	)
	key := fmt.Sprintf("book_detail:%d", input.ID)
	rCache := g.Redis("book_cache")
	if refresh {
		bookOutput, err = s.Detail(ctx, input)
		_, err = rCache.Set(ctx, key, bookOutput)
	} else {
		result, err := rCache.Get(ctx, key)
		if err != nil {
			return nil, gerror.Cause(err)
		}
		if result.IsEmpty() {
			bookOutput, err = s.Detail(ctx, input)
			if err == nil {
				_, err = rCache.Set(ctx, key, bookOutput)
			}
		} else {
			bookStr := result.String()
			err = json.Unmarshal([]byte(bookStr), &bookOutput)
		}
	}

	return bookOutput, gerror.Cause(err)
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
		CollectWebId: bookSource.CollectWebId,
		CustomRule:   webCollect.CustomRules,
		Rule:         webCollect.Rule,
		Url:          bookSource.Url,
		Domain:       fmt.Sprintf("%s://%s", webCollect.Scheme, webCollect.Domain),
		BookId:       bookSource.BookId,
		Content:      bookSource.Content,
		IsProxy:      webCollect.IsUseProxy == collect_web.IsUseProxyTrue,
		IsFinish: slices.Contains([]int{
			book2.FinishEnd,
			book2.FinishBreakUpdate,
		}, book.IsFinish),
		LastCollect: bookSource.LastCollectAt.Time,
		LastUpdate:  bookSource.LastUpdateAt,
	}, nil
}

// CacheRankWithNew 缓存新书排行榜
func (s *sBook) CacheRankWithNew(ctx context.Context, input model.CacheRankInput) (*model.CacheRankOutput, error) {
	m, err := s.listWithBookSource(ctx, func(g *gdb.Model) *gdb.Model {
		g = g.Where("add_at >= ?", time.Now().Add(-30*24*time.Hour).Format(time.DateTime)).
			Fields("id")
		return g
	})
	if err != nil {
		return nil, gerror.Cause(err)
	}
	var bookLogs []entity.BookLog
	// 获取新书列表
	err = dao.BookLog.Ctx(ctx).
		Where("source = ?", book_log.SourceForeign).
		Where("book_id in ?", m).
		Fields("book_id", "pv").
		OrderDesc("pv").
		Limit(200).
		Scan(&bookLogs)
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
	m, err := s.listWithBookSource(ctx, func(g *gdb.Model) *gdb.Model {
		g = g.Where("last_update_at > ?", time.Now().Add(-24*time.Hour).Format(time.DateTime)).
			Fields("id")
		return g
	})
	if err != nil {
		return nil, gerror.Cause(err)
	}
	var bookLogs []entity.BookLog
	err = dao.BookLog.Ctx(ctx).
		Where("book_id in ?", m).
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
	m, err := s.listWithBookSource(ctx, func(g *gdb.Model) *gdb.Model {
		return g.WhereIn("id", dao.BookRecommend.Ctx(ctx).Fields("book_id")).Fields("id")
	})
	if err != nil {
		return nil, gerror.Cause(err)
	}
	var bookLogs []entity.BookLog
	err = dao.BookLog.Ctx(ctx).
		Where("book_id in ?", m).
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
	m, err := s.listWithBookSource(ctx, func(g *gdb.Model) *gdb.Model {
		return g.Where("is_finish = ?", book2.FinishEnd).Fields("id")
	})
	if err != nil {
		return nil, gerror.Cause(err)
	}
	var bookLogs []entity.BookLog
	err = dao.BookLog.Ctx(ctx).
		Where("book_id in ?", m).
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
				AuthorId:         author.Id,
				Title:            input.Name,
				Description:      input.Description,
				Cover:            input.Cover,
				IsFinish:         time.Now().Sub(input.LastUpdated) > time.Hour*24*30,
				LastUpdateAt:     gtime.New(input.LastUpdated),
				AddAt:            gtime.Now(),
				DownloadChapters: "[]",
			})
			if err != nil {
				return gerror.Cause(err)
			}
			book = entity.Book{
				Id: uint(bookId),
			}
		} else if !reflect.ValueOf(book).IsZero() {
			_, err = dao.Book.Ctx(ctx).Where("title = ? and author_id = ?", input.Name, author.Id).Update(do.Book{
				Description:  input.Description,
				Cover:        input.Cover,
				IsFinish:     time.Now().Sub(input.LastUpdated) > time.Hour*24*30,
				LastUpdateAt: gtime.New(input.LastUpdated),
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
		err = global.Event.Process(event.BookSaveEvent, event.BookSavePayload{
			BookId: saveBookId,
		}, false)
	}

	return gerror.Cause(err)
}

// SaveBookToDisk 保存数据到本地
func (s *sBook) SaveBookToDisk(ctx context.Context, input model.SaveBookToDiskInput) (*model.SaveBookToDiskOutput, error) {
	// 获取保存书籍的路径
	pathVar, err := g.Cfg().Get(ctx, "book.download_path")
	if err != nil {
		return nil, gerror.Cause(err)
	}
	path := strings.TrimRight(pathVar.String(), "/")
	relatePath := s.DownloadBookPath(ctx, model.DownloadBookPath{
		Id:          input.Id,
		Title:       input.Title,
		ChapterName: input.ChapterName,
		Index:       input.Index,
	})
	local := storage.NewStorage(storage.NewILocal())
	err = local.Save(ctx, bytes.NewReader(input.Data), fmt.Sprintf("%s/%s", path, relatePath))

	return &model.SaveBookToDiskOutput{
		RelatePath: relatePath,
	}, gerror.Cause(err)
}

// DownloadBookPath 下载章节的文件路径
func (s *sBook) DownloadBookPath(ctx context.Context, input model.DownloadBookPath) string {
	return fmt.Sprintf("%08d-%s/%04d-%s.txt", input.Id, input.Title, input.Index, strings.ReplaceAll(input.ChapterName, "/", "_"))
}

// SaveBookChapters 保存书籍下载章节位置
func (s *sBook) SaveBookChapters(ctx context.Context, input model.SaveBookChapterInput) error {
	_, err := g.DB().Update(ctx, "book",
		fmt.Sprintf("download_chapters = JSON_ARRAY_APPEND(download_chapters, '$', JSON_OBJECT('index', %d, 'title', '%s', 'path', '%s'))", input.Index, input.ChapterName, input.Path),
		fmt.Sprintf("id = %d", input.BookId))

	return gerror.Cause(err)
}

// SaveBook 保存书籍信息
func (s *sBook) SaveBook(ctx context.Context, input model.SaveBookInput) (*model.SaveBookOutput, error) {
	// 获取要保存的分类信息
	category := input.Category

	// 获取作者信息
	var author entity.Author
	err := dao.Author.Ctx(ctx).Where("name = ?", input.Author).Scan(&author)
	if err != nil && !errors.Is(err, sql.ErrNoRows) {
		return nil, gerror.Cause(err)
	}

	// 获取书籍信息
	var book entity.Book
	if author.Id != 0 {
		err = dao.Book.Ctx(ctx).
			Where("title", input.BookName).
			Where("author_id", author.Id).
			Scan(&book)
		if err != nil && !errors.Is(err, sql.ErrNoRows) {
			return nil, gerror.Cause(err)
		}
	}

	// 获取源站ID
	collectWebRecord, err := dao.CollectWeb.Ctx(ctx).
		WhereIn("domain", input.Domains).
		Fields("id", "domain").
		All()
	var collectWebs []entity.CollectWeb

	if err == nil && !collectWebRecord.IsEmpty() {
		err = collectWebRecord.Structs(&collectWebs)
	}
	if err != nil {
		return nil, gerror.Cause(err)
	}
	collectWebMap := map[string]uint{}
	var webSourceIds []uint
	for _, collectWebVal := range collectWebs {
		collectWebMap[collectWebVal.Domain] = collectWebVal.Id
		webSourceIds = append(webSourceIds, collectWebVal.Id)
	}

	// 获取书籍日志
	var bookLog entity.BookLog
	if book.Id != 0 && input.CollectSourceUrl != "" {
		logRecord, err := dao.BookLog.Ctx(ctx).Where("book_id = ?", book.Id).
			Where("source = ?", book_log.SourceForeign).
			Where("analysis_url = ?", input.CollectSourceUrl).
			One()
		if err == nil && !logRecord.IsEmpty() {
			err = logRecord.Struct(&bookLog)
		}
		if err != nil {
			return nil, gerror.Cause(err)
		}
	}

	// 书籍的标签
	keywords := input.Tags

	// 获取书籍的状态
	var bookIsFinish int
	if input.BookFinish == 1 {
		bookIsFinish = book2.FinishEnd
	} else {
		if book.Id == 0 {
			bookIsFinish = book2.FinishLoading
		} else {
			bookIsFinish = book2.FinishEnd
		}
	}

	err = g.DB().Transaction(ctx, func(ctx context.Context, tx gdb.TX) error {
		var err error

		// 保存作者
		if author.Id == 0 {
			authorResult, err := tx.Model("author").Ctx(ctx).Data(do.Author{
				Name: input.Author,
			}).Insert()
			var authorId int64
			if err == nil {
				authorId, err = authorResult.LastInsertId()
				author.Id = uint(authorId)
			}
			if err != nil {
				return err
			}
		}

		// 判断加入源站
		var insertDomain []do.CollectWeb
		for _, domain := range input.Domains {
			if _, ok := collectWebMap[domain]; !ok {
				insertDomain = append(insertDomain, do.CollectWeb{
					Domain: domain,
					Rule:   input.DomainRules[domain].Rule,
					Name:   input.DomainRules[domain].Name,
				})
			}
		}
		if len(insertDomain) > 0 {
			_, err = tx.Model("collect_web").Ctx(ctx).Data(insertDomain).Insert()
			if err != nil {
				return err
			}
			collectWebRecords, err := tx.Model("collect_web").Ctx(ctx).
				WhereIn("domain", input.Domains).
				Fields("id", "domain").
				All()
			if err == nil && !collectWebRecords.IsEmpty() {
				err = collectWebRecords.Structs(&collectWebs)
			}
			if err != nil {
				return err
			}
			webSourceIds = nil
			for _, collectWebVal := range collectWebs {
				collectWebMap[collectWebVal.Domain] = collectWebVal.Id
				webSourceIds = append(webSourceIds, collectWebVal.Id)
			}
		}

		// 保存书籍
		if book.Id == 0 {
			var err error
			bookResult, err := tx.Model("book").Ctx(ctx).Data(do.Book{
				AuthorId:         author.Id,
				CollectBookId:    input.BookSourceId,
				Title:            input.BookName,
				Description:      input.BookIntro,
				Cover:            input.Cover,
				IsFinish:         bookIsFinish,
				AddAt:            gtime.New(input.AddTime),
				LastUpdateAt:     gtime.New(input.UpTime),
				DownloadChapters: "[]",
			}).Insert()
			if err == nil {
				bookId, err := bookResult.LastInsertId()
				if err == nil {
					book.Id = uint(bookId)
					book.IsFinish = bookIsFinish
				}
			}
			// 添加分类关联
			if err == nil {
				_, err = tx.Model("book_category_relation").Ctx(ctx).Data(do.BookCategoryRelation{
					BookId:     book.Id,
					CategoryId: category.Id,
				}).Insert()
			}
			if err != nil {
				return err
			}
		} else {
			_, err = tx.Model("book").Ctx(ctx).Where("id", book.Id).Update(do.Book{
				IsFinish:      bookIsFinish,
				CollectBookId: input.BookSourceId,
			})
			if err != nil {
				return err
			}
		}

		// 判断加入书籍浏览日志
		if bookLog.Id != 0 {
			_, err = tx.Model("book_log").Ctx(ctx).Where("id = ?", bookLog.Id).Update(do.BookLog{
				Pv: input.BookAllVisit,
			})
		} else {
			_, err = tx.Model("book_log").Ctx(ctx).Save(do.BookLog{
				BookId:      book.Id,
				Pv:          input.BookAllVisit,
				Source:      book_log.SourceForeign,
				AnalysisUrl: input.CollectSourceUrl,
			})
		}
		if err != nil {
			return err
		}

		// 新增标签
		if len(keywords) > 0 {
			tagsDo := []do.BookTag{}
			for _, tag := range keywords {
				tagsDo = append(tagsDo, do.BookTag{
					Name: tag,
				})
			}
			_, err = tx.Model("book_tag").Ctx(ctx).Save(tagsDo)
			if err != nil {
				return err
			}
			tagRecord, err := tx.Model("book_tag").Ctx(ctx).WhereIn("name", keywords).All()
			if err != nil {
				return err
			}
			var tags []entity.BookTag
			err = tagRecord.Structs(&tags)
			if err != nil {
				return err
			}
			tagsMap := map[string]uint{}
			tagIds := []uint{}
			for _, tag := range tags {
				tagsMap[tag.Name] = tag.Id
				tagIds = append(tagIds, tag.Id)
			}

			var tagsRelations []entity.BookTagRelation
			bookTagRelationRecord, err := dao.BookTagRelation.Ctx(ctx).Where("book_id = ?", book.Id).WhereIn("tag_id", tagIds).All()
			if err != nil {
				return err
			}
			err = bookTagRelationRecord.Structs(&tagsRelations)
			if err != nil {
				return err
			}
			tagRelationMap := map[uint]uint{}
			for _, tagRelationVal := range tagsRelations {
				tagRelationMap[tagRelationVal.TagId] = tagRelationVal.Id
			}

			// 添加标签关联
			var insertTagRelation []interface{}
			for _, keyword := range keywords {
				if tagId, ok := tagsMap[keyword]; ok {
					// 判断是否已经存在关联
					if _, ok := tagRelationMap[tagId]; !ok {
						insertTagRelation = append(insertTagRelation, do.BookTagRelation{
							BookId: book.Id,
							TagId:  tagId,
						})
					}
				}
			}
			if len(insertTagRelation) > 0 {
				_, err = tx.Model("book_tag_relation").Ctx(ctx).Data(insertTagRelation).Save()
				if err != nil {
					return err
				}
			}
		}

		// 判断书籍源是否存在
		bookSourceRecords, err := tx.Model("book_source").Ctx(ctx).
			Where("book_id = ?", book.Id).
			WhereIn("collect_web_id", webSourceIds).All()
		if err == nil {
			var bookSources []entity.BookSource
			err = bookSourceRecords.Structs(&bookSources)
			if err != nil && !errors.Is(err, sql.ErrNoRows) {
				return err
			}
			var bookSourceUrls []string
			for _, bookSourceVal := range bookSources {
				bookSourceUrls = append(bookSourceUrls, bookSourceVal.Url)
			}
			var insertBookSource []interface{}
			// 排序
			slices.Sort[[]string, string](bookSourceUrls)
			for _, source := range input.Sources {
				// 当前源不存在的话
				if _, ok := slices.BinarySearch[[]string, string](bookSourceUrls, source.Url); !ok {
					u, err := url.Parse(source.Url)
					if err != nil {
						continue
					}
					var cwId uint = 0
					if collectWebId, ok := collectWebMap[u.Hostname()]; ok {
						cwId = collectWebId
					}
					if err != nil {
						return err
					}
					insertBookSource = append(insertBookSource, do.BookSource{
						BookId:          book.Id,
						CollectWebId:    cwId,
						Url:             source.Url,
						ChapterNumber:   source.ChapterNumber,
						LastChapterName: source.LastChapter,
						LastCollectAt:   gtime.New(time.Now()),
					})
				}
			}
			if len(insertBookSource) > 0 {
				_, err = tx.Model("book_source").Ctx(ctx).Data(insertBookSource).Insert()
			}
		}

		return err
	})

	err = global.Event.Process(event.BookSaveEvent, event.BookSavePayload{
		BookId: int(book.Id),
	}, false)

	return nil, gerror.Cause(err)
}
