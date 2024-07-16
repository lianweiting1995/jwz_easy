package job

import (
	"time"

	"github.com/gogf/gf/v2/database/gdb"
	"github.com/gogf/gf/v2/errors/gerror"
	"github.com/gogf/gf/v2/os/gcron"
	"golang.org/x/net/context"

	"jwz_easy/app/api/internal/conf"
	"jwz_easy/app/api/internal/const/job"
	"jwz_easy/app/api/internal/dao"
	"jwz_easy/app/api/internal/model"
	"jwz_easy/app/api/internal/model/do"
	"jwz_easy/app/api/internal/model/entity"
	"jwz_easy/app/api/internal/service"
)

type sJob struct {
}

func init() {
	service.RegisterJob(New())
}

func New() service.IJob {
	return &sJob{}
}

func (s *sJob) GetJobsWithCache(ctx context.Context) (*model.JobOutput, error) {
	var jobs []entity.Job
	err := dao.Job.Ctx(ctx).Cache(gdb.CacheOption{
		Name:     "jobs",
		Duration: time.Hour,
	}).Where("state = ?", job.JobStateTrue).Scan(&jobs)

	if err != nil {
		return nil, gerror.Cause(err)
	}

	output := &model.JobOutput{
		Jobs: []model.Job{},
	}
	if jobs != nil {
		for _, val := range jobs {
			output.Jobs = append(output.Jobs, model.Job{
				Name:    val.Name,
				Runtime: val.RunTime,
				Type:    int(val.Type),
				Params:  val.Params,
			})
		}
	}

	return output, nil
}

func (s *sJob) UpdateJob(ctx context.Context, input model.UpdateJobInput) (*model.UpdateJobOutput, error) {
	var (
		params string
		err    error
	)

	updateJob := do.Job{
		Desc:    input.Desc,
		State:   input.State,
		RunTime: input.Runtime,
	}
	if input.Params != nil {
		// 更新数据
		params, err = input.Params.String()
		if err != nil {
			return nil, gerror.Cause(err)
		}
		updateJob.Params = params
	}
	_, err = dao.Job.Ctx(ctx).Where("id = ?", input.Id).Update(updateJob)
	if err != nil {
		return nil, gerror.Cause(err)
	}

	// 移除缓存
	var jobs []entity.Job
	err = dao.Job.Ctx(ctx).Cache(gdb.CacheOption{
		Name:     "jobs",
		Duration: -1,
	}).Where("state = ?", job.JobStateTrue).Scan(&jobs)
	if err != nil {
		return nil, gerror.Cause(err)
	}
	cronHandle := conf.Cron(input.Type).SetName(input.Name).SetParams(params)
	entry := gcron.Search(input.Name)
	// 移除任务
	if entry != nil {
		gcron.Remove(input.Name)
	}

	if input.State == job.JobStateTrue {
		// 添加任务
		_, err = gcron.AddSingleton(context.Background(), input.Runtime, cronHandle.Handle, input.Name)
		if err != nil {
			return nil, gerror.Cause(err)
		}
	}

	return nil, nil
}
