package dashboard

import (
	"context"
	"jwz_easy/app/api/internal/model"
	"jwz_easy/app/api/internal/service"

	"github.com/gogf/gf/v2/errors/gerror"

	"jwz_easy/app/api/admin/dashboard/v1"
)

func (c *ControllerV1) ReadUv(ctx context.Context, req *v1.ReadUvReq) (res *v1.ReadUvRes, err error) {
	output, err := service.BookLog().AnalysisBookLog(ctx, model.AnalysisBookLogInput{
		Day: 7,
	})
	if err != nil {
		return nil, gerror.Cause(err)
	}
	var result []v1.Data
	for bookName, dateList := range output.List {
		for date, number := range dateList {
			result = append(result, v1.Data{
				Date:  string(date),
				Type:  string(bookName),
				Value: number,
			})
		}
	}

	return (*v1.ReadUvRes)(&result), nil
}
