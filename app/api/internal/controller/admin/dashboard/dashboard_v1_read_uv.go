package dashboard

import (
	"context"
	"jwz_easy/app/api/admin/dashboard/v1"
	"jwz_easy/app/api/internal/model"
	"jwz_easy/app/api/internal/service"
)

func (c *ControllerV1) ReadUv(ctx context.Context, req *v1.ReadUvReq) (res *v1.ReadUvRes, err error) {
	output, err := service.BookLog().AnalysisBookLog(ctx, model.AnalysisBookLogInput{
		Day: 7,
	})
	if err != nil {
		return nil, err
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
