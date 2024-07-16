package job_test

import (
	"context"
	"fmt"
	"testing"
	"time"

	_ "github.com/gogf/gf/contrib/drivers/mysql/v2"
	_ "github.com/gogf/gf/contrib/nosql/redis/v2"
	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/os/gcache"
	"github.com/gogf/gf/v2/os/gcron"

	"jwz_easy/app/api/internal/conf"
	job2 "jwz_easy/app/api/internal/const/job"
	"jwz_easy/app/api/internal/logic/job"
	"jwz_easy/app/api/internal/model"
)

func init() {
	redisCache := gcache.NewAdapterRedis(g.Redis())
	g.DB().GetCache().SetAdapter(redisCache)
}

func TestSJob_GetJobsWithCache(t *testing.T) {
	jobObj := job.New()
	ctx := context.Background()
	output, err := jobObj.GetJobsWithCache(ctx)
	if err != nil {
		panic(err)
	}
	fmt.Println(output)
}

func TestSJob_UpdateJob(t *testing.T) {
	jobObj := job.New()
	ctx := context.Background()
	_, err := gcron.Add(ctx, "*/5 * * * * *", conf.Cron(999).SetName("demo").Handle, "demo")
	if err != nil {
		panic(err)
	}
	_, err = jobObj.UpdateJob(ctx, model.UpdateJobInput{
		Name:    "demo",
		State:   job2.JobStateTrue,
		Id:      1,
		Type:    999,
		Desc:    "demo description",
		Runtime: "*/15 * * * * *",
	})
	if err != nil {
		panic(err)
	}

	fmt.Println("等待处理中")
	time.Sleep(10 * time.Minute)
}
