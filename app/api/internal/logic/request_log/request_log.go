package request_log

import (
	"database/sql"
	"errors"
	"fmt"
	"github.com/gogf/gf/v2/errors/gerror"
	"github.com/gogf/gf/v2/os/gmlock"
	"golang.org/x/net/context"
	"jwz_easy/app/api/internal/dao"
	"jwz_easy/app/api/internal/helper"
	"jwz_easy/app/api/internal/model"
	"jwz_easy/app/api/internal/model/do"
	"jwz_easy/app/api/internal/model/entity"
	"jwz_easy/app/api/internal/service"
	"strings"
	"time"
)

type sRequestLog struct {
}

func init() {
	service.RegisterRequestLog(New())
}

func New() service.IRequestLog {
	return &sRequestLog{}
}

// RequestLogSave 保存请求IP
func (s *sRequestLog) RequestLogSave(ctx context.Context, input model.RequestLogSaveInput) (*model.RequestLogSaveOutput, error) {
	now := time.Now().Format(time.DateOnly)
	splitData := strings.Split(now, "-")
	key := fmt.Sprintf("%s_%s_%s_%s_%s", input.IP, input.Host, splitData[0], splitData[1], splitData[2])
	gmlock.Lock(key)
	defer gmlock.Unlock(key)

	var requestLog entity.RequestLog
	err := dao.RequestLog.Ctx(context.Background()).
		Where("ip = ? and host = ? and year = ? and month = ? and day= ?", input.IP, input.Host, splitData[0], splitData[1], splitData[2]).
		Fields("id").Scan(&requestLog)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			_, err = dao.RequestLog.Ctx(context.Background()).Save(do.RequestLog{
				Ip:     input.IP,
				Uid:    input.Uid,
				Year:   splitData[0],
				Month:  splitData[1],
				Day:    splitData[2],
				Host:   input.Host,
				Number: 1,
			})
			return nil, gerror.Cause(err)
		}
	}
	_, err = dao.RequestLog.Ctx(ctx).Where("id = ?", requestLog.Id).Increment("number", 1)

	return nil, gerror.Cause(err)
}

// AnalysisLastDayWithDomain 统计临近最后指定天数的访问数据
func (s *sRequestLog) AnalysisLastDayWithDomain(ctx context.Context, input model.AnalysisLastDayInput) (*model.AnalysisLastDayWithDomainOutput, error) {
	countMap, err := analysisLastDay[model.TDomain](ctx, "host", input)

	return &model.AnalysisLastDayWithDomainOutput{
		RequestAnalysis: countMap,
	}, gerror.Cause(err)
}

// analysisLastDay
func analysisLastDay[T model.TIp | model.TDomain](ctx context.Context, flag string, input model.AnalysisLastDayInput) (map[T]map[model.TDate]int, error) {

	dateRange := helper.GetLastDay(input.Day)
	var where []string
	for _, val := range dateRange {
		splitDate := strings.Split(val, "-")
		where = append(where, fmt.Sprintf("(year = %s and month = %s and day = %s)", splitDate[0], splitDate[1], splitDate[2]))
	}
	var logs []model.AnalysisLog[T]
	err := dao.RequestLog.Ctx(ctx).Where(strings.Join(where, " or ")).
		Fields(flag+" as flag", "sum(number) as count", "concat(year, '-', month, '-', day) as date").
		Group(fmt.Sprintf("%s, year, month, day", flag)).
		Scan(&logs)
	if err != nil {
		return nil, gerror.Cause(err)
	}

	countMap := map[T]map[model.TDate]int{}
	for _, val := range logs {
		if _, ok := countMap[val.Flag]; !ok {
			countMap[val.Flag] = map[model.TDate]int{}
		}
		countMap[val.Flag][model.TDate(val.Date)] = val.Count
	}

	for key, analysis := range countMap {
		for _, date := range dateRange {
			if _, ok := analysis[model.TDate(date)]; !ok {
				countMap[key][model.TDate(date)] = 0
			}
		}
	}

	return countMap, nil
}

func (s *sRequestLog) AnalysisLastDayWithIp(ctx context.Context, input model.AnalysisLastDayInput) (*model.AnalysisLastDayWithIpOutput, error) {
	countMap, err := analysisLastDay[model.TIp](ctx, "ip", input)

	return &model.AnalysisLastDayWithIpOutput{
		RequestAnalysis: countMap,
	}, gerror.Cause(err)
}
