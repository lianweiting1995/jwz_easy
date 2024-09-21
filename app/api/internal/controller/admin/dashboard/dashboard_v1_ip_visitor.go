package dashboard

import (
	"context"
	"jwz_easy/app/api/internal/model"
	"jwz_easy/app/api/internal/service"

	"github.com/gogf/gf/v2/errors/gerror"

	"jwz_easy/app/api/admin/dashboard/v1"
)

func (c *ControllerV1) IPVisitor(ctx context.Context, req *v1.IPVisitorReq) (res *v1.IPVisitorRes, err error) {
	output, err := service.RequestLog().AnalysisGroup(ctx, model.AnalysisLastDayInput{
		Day: 1,
	})
	if err != nil {
		return nil, gerror.Cause(err)
	}

	result := make(map[string][]v1.IP)

	for _, val := range output.Group {
		if _, ok := result[val.Domain]; !ok {
			result[val.Domain] = []v1.IP{}
		}
		result[val.Domain] = append(result[val.Domain], v1.IP{
			IP:    val.IP,
			Count: val.Count,
		})
	}

	return (*v1.IPVisitorRes)(&result), nil
}
