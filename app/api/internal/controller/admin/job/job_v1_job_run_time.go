package job

import (
	"context"

	"jwz_easy/app/api/admin/job/v1"
)

func (c *ControllerV1) JobRunTime(ctx context.Context, req *v1.JobRunTimeReq) (res *v1.JobRunTimeRes, err error) {
	return &v1.JobRunTimeRes{
		Items: []v1.RunTime{
			{
				Name:  "月",
				Desc:  "每个月执行一次",
				Value: "@monthly",
			},
			{
				Name:  "周",
				Desc:  "每周执行一次",
				Value: "@weekly",
			},
			{
				Name:  "日",
				Desc:  "每日执行一次",
				Value: "@daily",
			},
			{
				Name:  "时",
				Desc:  "每小时执行一次",
				Value: "@hourly",
			},
			{
				Name:  "两个时",
				Desc:  "每隔两个小时执行一次",
				Value: "@hourly",
			},
			{
				Name:  "每30分",
				Desc:  "每隔三十分执行一次",
				Value: "# */30 * * * *",
			},
			{
				Name:  "每分",
				Desc:  "每隔一分执行一次",
				Value: "# * * * * *",
			},
			{
				Name:  "每30秒",
				Desc:  "每隔三十秒执行一次",
				Value: "*/30 * * * * *",
			},
			{
				Name:  "0点",
				Desc:  "每天 0 点执行",
				Value: "# 0 0 * * *",
			},
			{
				Name:  "1点",
				Desc:  "每天 1 点执行",
				Value: "# 0 1 * * *",
			},
			{
				Name:  "9-18/30",
				Desc:  "每天9点到18点，每隔30分钟执行一次",
				Value: "# */30 9-18 * * *",
			},
			{
				Name:  "周一/周五，9:00",
				Desc:  "每周一和周五在9点执行一次",
				Value: "# 0 9 * * MON,FRI",
			},
		},
	}, nil
}
