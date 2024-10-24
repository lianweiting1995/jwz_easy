package book

import (
	"context"
	"database/sql"
	"errors"
	"github.com/gogf/gf/v2/errors/gerror"
	"github.com/gogf/gf/v2/os/gtime"
	"jwz_easy/app/api/internal/dao"
	"jwz_easy/app/api/internal/helper"
	"jwz_easy/app/api/internal/model/entity"

	"jwz_easy/app/api/admin/book/v1"
)

type bookLogStruct struct {
	PvCount uint `json:"pv_count"`
	BookId  uint `json:"book_id"`
}

func (c *ControllerV1) RecentlyRead(ctx context.Context, req *v1.RecentlyReadReq) (res *v1.RecentlyReadRes, err error) {
	bookLogDao := dao.BookLog.Ctx(ctx).Where("analysis_url = ''").
		WhereGTE("date", req.StartDate).
		WhereLTE("date", req.EndDate)

	var books []entity.Book
	err = dao.Book.Ctx(ctx).
		WhereIn("id", bookLogDao.Fields("book_id")).
		Fields("id", "title", "author_id", "cover", "cover_path", "last_update_at", "is_show", "is_recommend").
		Scan(&books)
	if err != nil {
		return nil, gerror.Cause(err)
	}
	bookIds := helper.Iterate[entity.Book, uint](books, func(book entity.Book) uint {
		return book.Id
	})

	// 获取PV
	var bookLogs []bookLogStruct
	err = bookLogDao.WhereIn("book_id", bookIds).Group("book_id").Fields("book_id", "sum(pv) as pv_count").Scan(&bookLogs)
	if err != nil && !errors.Is(err, sql.ErrNoRows) {
		return nil, gerror.Cause(err)
	}
	pvMap := helper.Map[bookLogStruct, uint, uint](bookLogs, func(item bookLogStruct, result map[uint]uint) {
		result[item.BookId] = item.PvCount
	})

	// 获取上一次间隔的浏览次数
	limit := gtime.NewFromStr(req.EndDate).UnixMicro() - gtime.NewFromStr(req.StartDate).UnixMicro()
	lastStartDate := gtime.NewFromTimeStamp(gtime.NewFromStr(req.StartDate).UnixMicro() - limit).Format("Y-m-d")
	var lastBookLog []bookLogStruct
	err = dao.BookLog.Ctx(ctx).WhereIn("book_id", bookIds).
		Where("analysis_url = ''").
		WhereGTE("date", lastStartDate).
		WhereLT("date", req.StartDate).
		Group("book_id").
		Fields("book_id", "sum(pv) as pv_count").
		Scan(&lastBookLog)
	if err != nil && !errors.Is(err, sql.ErrNoRows) {
		return nil, gerror.Cause(err)
	}
	lastPvMap := helper.Map[bookLogStruct, uint, uint](lastBookLog, func(item bookLogStruct, result map[uint]uint) {
		result[item.BookId] = item.PvCount
	})

	list := helper.Iterate[entity.Book, *v1.Book](books, func(book entity.Book) *v1.Book {
		b := formatBook(ctx, bookDetail{Book: book})

		return &b
	})
	err = getAuthors(ctx, books, list)
	if err != nil {
		return nil, gerror.Cause(err)
	}

	var result []v1.RecentlyRead
	helper.Each(list, func(v *v1.Book) {
		var (
			pv     int
			lastPv int
		)
		if p, ok := pvMap[v.ID]; ok {
			pv = int(p)
		}
		if p, ok := lastPvMap[v.ID]; ok {
			lastPv = int(p)
		}
		trend := pv - lastPv

		result = append(result, v1.RecentlyRead{
			BookId:       v.ID,
			Title:        v.Title,
			Cover:        v.Cover,
			LastUpdateAt: v.LastUpdateAt,
			Author:       v.Author,
			PV:           uint(pv),
			Trend:        trend,
		})
	})

	return &v1.RecentlyReadRes{
		List: result,
	}, nil
}
