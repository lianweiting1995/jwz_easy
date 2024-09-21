package book_log

import (
	"github.com/gogf/gf/v2/errors/gerror"
	"golang.org/x/net/context"
	"jwz_easy/app/api/internal/const/book_log"
	"jwz_easy/app/api/internal/dao"
	"jwz_easy/app/api/internal/helper"
	"jwz_easy/app/api/internal/model"
	"jwz_easy/app/api/internal/model/entity"
	"jwz_easy/app/api/internal/service"
	"time"
)

type sBookLog struct {
}

func init() {
	service.RegisterBookLog(New())
}

func New() service.IBookLog {
	return &sBookLog{}
}

func (s *sBookLog) Save(ctx context.Context, input model.BookLogInput) error {

	return nil
}

func (s *sBookLog) AnalysisBookLog(ctx context.Context, input model.AnalysisBookLogInput) (*model.AnalysisBookLogOutput, error) {
	curDate := time.Now().Add(-24 * time.Hour * time.Duration(input.Day)).Format(time.DateOnly)

	var bookLogAnalysis []model.BookLogAnalysis
	err := dao.BookLog.Ctx(ctx).Where("date >= ? and source = ?", curDate, book_log.SourceLocal).
		Fields("sum(pv) as count", "book_id", "date").
		Group("book_id, date").
		Scan(&bookLogAnalysis)
	if err != nil {
		return nil, gerror.Cause(err)
	}

	if len(bookLogAnalysis) == 0 {
		return &model.AnalysisBookLogOutput{}, nil
	}

	bookIds := helper.Iterate[model.BookLogAnalysis, int](bookLogAnalysis, func(analysis model.BookLogAnalysis) int {
		return analysis.BookId
	})
	var books []entity.Book
	err = dao.Book.Ctx(ctx).WhereIn("id", bookIds).Fields("id", "title").
		Scan(&books)
	if err != nil {
		return nil, gerror.Cause(err)
	}
	bookMap := helper.Map[entity.Book, uint, string](books, func(item entity.Book, result map[uint]string) {
		result[item.Id] = item.Title
	})

	countMap := map[model.BookName]map[model.Date]int{}
	for _, val := range bookLogAnalysis {
		bookName, ok := bookMap[uint(val.BookId)]
		if !ok {
			continue
		}
		bn := model.BookName(bookName)
		bd := model.Date(val.Date)
		if _, ok := countMap[bn]; !ok {
			countMap[bn] = map[model.Date]int{}
		}
		countMap[bn][bd] = val.Count
	}

	rangeDate := helper.GetLastDay(input.Day)
	for bookName, item := range countMap {
		for _, date := range rangeDate {
			bd := model.Date(date)
			if _, ok := item[bd]; !ok {
				countMap[bookName][bd] = 0
			}
		}
	}

	return &model.AnalysisBookLogOutput{
		List: countMap,
	}, nil
}

// ReadRankListWithPv 根据阅读数排行
func (s *sBookLog) ReadRankListWithPv(ctx context.Context, input model.ReadRankListWithPvInput) (*model.ReadRankListOutput, error) {
	dates := helper.GetLastDay(input.Day)
	var rankList []*model.ReadLogRank
	d := dao.BookLog.Ctx(ctx).WhereIn("date", dates).Where("source = ?", book_log.SourceLocal).
		Group("book_id").Fields("sum(pv) as pv_sum, book_id").
		OrderDesc("pv_sum")
	if input.Limit > 0 {
		d = d.Limit(input.Limit)
	}
	err := d.Scan(&rankList)

	return &model.ReadRankListOutput{
		List: rankList,
	}, gerror.Cause(err)
}
