package book

import (
	"database/sql"
	"fmt"
	"github.com/gogf/gf/v2/database/gdb"
	"github.com/gogf/gf/v2/database/gredis"
	"github.com/gogf/gf/v2/errors/gerror"
	"github.com/gogf/gf/v2/frame/g"
	"github.com/pkg/errors"
	"golang.org/x/net/context"
	book2 "jwz_easy/app/api/internal/const/book"
	"jwz_easy/app/api/internal/const/book_log"
	"jwz_easy/app/api/internal/dao"
	"jwz_easy/app/api/internal/helper"
	"jwz_easy/app/api/internal/model"
	"jwz_easy/app/api/internal/model/entity"
	"strconv"
	"strings"
)

// CacheRankWithNew 缓存新书排行榜
func (s *sBook) CacheRankWithNew(ctx context.Context, input model.CacheRankInput) (*model.CacheRankOutput, error) {
	m, err := s.listWithBookSource(ctx, func(g *gdb.Model) *gdb.Model {
		g = g.Fields("id").OrderDesc("add_at")
		return g
	}, withCategory(ctx, input.Sex.Int()))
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
		Sex:      input.Sex,
	})
}

// CacheRankWithUpdate 缓存更新排行榜
func (s *sBook) CacheRankWithUpdate(ctx context.Context, input model.CacheRankInput) (*model.CacheRankOutput, error) {
	m, err := s.listWithBookSource(ctx, func(g *gdb.Model) *gdb.Model {
		g = g.Fields("id").OrderDesc("last_update_at")
		return g
	}, withCategory(ctx, input.Sex.Int()))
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
		Sex:      input.Sex,
	})
}

// CacheRankWithRecommend 缓存推荐数据
func (s *sBook) CacheRankWithRecommend(ctx context.Context, input model.CacheRankInput) (*model.CacheRankOutput, error) {
	key := cacheRankRecommend
	if input.Sex != "" {
		key = fmt.Sprintf("%s:%d", cacheRankRecommend, input.Sex.Int())
	}

	// 清理缓存数据
	_, err := g.Redis().Del(ctx, key)
	if err != nil {
		return nil, gerror.Cause(err)
	}
	// 获取推荐数据
	var recommends []*entity.BookRecommend
	err = dao.BookRecommend.Ctx(ctx).Scan(&recommends)
	if err != nil {
		return nil, gerror.Cause(err)
	}

	var bookIds []uint
	recommendMap := map[uint]uint{}

	helper.Each[entity.BookRecommend](recommends, func(e *entity.BookRecommend) {
		bookIds = append(bookIds, e.BookId)
		recommendMap[e.BookId] = e.Weight
	})

	m, err := s.listWithBookSource(ctx, func(g *gdb.Model) *gdb.Model {
		return g.WhereIn("id", bookIds).Fields("id")
	}, withCategory(ctx, input.Sex.Int()))
	if err != nil {
		return nil, gerror.Cause(err)
	}
	var books []entity.Book
	err = m.Scan(&books)
	if err != nil {
		return nil, gerror.Cause(err)
	}

	bookLogs := helper.Iterate[entity.Book, entity.BookLog](books, func(book entity.Book) entity.BookLog {
		var weight uint = 0
		if w, ok := recommendMap[book.Id]; ok {
			weight = w
		}
		return entity.BookLog{
			Pv:     weight,
			BookId: book.Id,
		}
	})

	return s.cacheRank(ctx, model.CacheRankInput{
		CacheKey: cacheRankRecommend,
		BookLogs: bookLogs,
		Sex:      input.Sex,
	})
}

// CacheRankWithFinish 缓存完本数据
func (s *sBook) CacheRankWithFinish(ctx context.Context, input model.CacheRankInput) (*model.CacheRankOutput, error) {
	m, err := s.listWithBookSource(ctx, func(g *gdb.Model) *gdb.Model {
		return g.Where("is_finish = ?", book2.FinishEnd).
			Fields("id").
			OrderDesc("last_update_at")
	}, withCategory(ctx, input.Sex.Int()))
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
		Sex:      input.Sex,
	})
}

func (s *sBook) cacheRank(ctx context.Context, input model.CacheRankInput) (*model.CacheRankOutput, error) {
	bookLogs := input.BookLogs
	key := input.CacheKey
	if input.Sex.Int() != 0 {
		key = fmt.Sprintf("%s:%d", input.CacheKey, input.Sex.Int())
	}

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

	var ids []string
	sort := "case id"

	for index, id := range bookIds {
		ids = append(ids, strconv.Itoa(id))
		sort = fmt.Sprintf("%s when %d then %d", sort, id, index)
	}
	sqlStr := fmt.Sprintf("select id,author_id,collect_book_id,last_book_source_id,title,user_collect_number,description,cover,cover_path,is_finish,add_at,last_update_at,chapter_number,last_chapter_name,created_at,updated_at from book where id in (%s) and deleted_at is null order by %s end", strings.Join(ids, ","), sort)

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
	key := input.Type
	if input.Sex.Int() != 0 {
		key = fmt.Sprintf("%s:%d", input.Type, input.Sex.Int())
	}

	gVar, err := g.Redis().ZRevRange(ctx, key, 0, -1)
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
