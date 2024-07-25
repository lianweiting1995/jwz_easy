package request_log

import (
	"database/sql"
	"errors"
	"github.com/gogf/gf/v2/errors/gerror"
	"golang.org/x/net/context"
	"jwz_easy/app/api/internal/dao"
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
	var requestlog entity.RequestLog
	err := dao.RequestLog.Ctx(context.Background()).
		Where("ip = ? and host = ? and year = ? and month = ? and day= ?", input.IP, input.Host, splitData[0], splitData[1], splitData[2]).
		Fields("id").Scan(&requestlog)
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
	_, err = dao.RequestLog.Ctx(ctx).Where("id = ?", requestlog.Id).Increment("number", 1)

	return nil, gerror.Cause(err)
}
