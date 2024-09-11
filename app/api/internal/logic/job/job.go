package job

import (
	"encoding/json"
	"github.com/gogf/gf/v2/frame/g"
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

// CreateJob 新增定时任务
func (s *sJob) CreateJob(ctx context.Context, input model.CreateJobInput) error {
	// 检测任务是否存在
	count, err := dao.Job.Ctx(ctx).Where("name = ?", input.Name).Count()
	if err != nil {
		return gerror.Cause(err)
	}
	if count > 0 {
		return gerror.New("job is exists")
	}
	_, err = dao.Job.Ctx(ctx).Insert(do.Job{
		Name:    input.Name,
		Desc:    input.Desc,
		Type:    input.Type,
		Params:  input.Params,
		State:   input.State,
		RunTime: input.Runtime,
	})

	// 移除缓存
	err = s.CleanCache(ctx)
	if err != nil {
		return gerror.Cause(err)
	}

	// 加入任务
	if input.State == job.JobStateTrue {
		params, err := input.Params.String()
		if err != nil {
			return gerror.Cause(err)
		}
		cronHandle := conf.Cron(input.Type).SetName(input.Name).SetParams(params)
		// 添加任务
		_, err = gcron.AddSingleton(context.Background(), input.Runtime, cronHandle.Handle, input.Name)
	}

	return gerror.Cause(err)
}

// PushJob 投递任务直接运行
func (s *sJob) PushJob(ctx context.Context, input model.PushJobInput) error {
	params, err := input.Params.String()
	if err != nil {
		return gerror.Cause(err)
	}
	conf.Cron(input.Type).SetName(input.Name).SetParams(params).Handle(ctx)

	return nil
}

func (s *sJob) UpdateJob(ctx context.Context, input model.UpdateJobInput) (*model.UpdateJobOutput, error) {
	var c entity.Job
	err := dao.Job.Ctx(ctx).Where("id = ?", input.Id).Scan(&c)
	if err != nil {
		return nil, gerror.Cause(err)
	}

	var (
		params string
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

	err = s.CleanCache(ctx)
	if err != nil {
		return nil, gerror.Cause(err)
	}

	cronHandle := conf.Cron(input.Type).SetName(c.Name).SetParams(params)
	entry := gcron.Search(c.Name)
	// 移除任务
	if entry != nil {
		gcron.Remove(c.Name)
	}

	if input.State == job.JobStateTrue && g.Cfg().MustGet(ctx, "cron.switch").Bool() {
		// 添加任务
		_, err = gcron.AddSingleton(context.Background(), input.Runtime, cronHandle.Handle, c.Name)
		if err != nil {
			return nil, gerror.Cause(err)
		}
	}

	return nil, nil
}

// GetCronParams 提取参数
func (s *sJob) GetCronParams(ctx context.Context, input model.GetCronParamsInput) (model.ICron, error) {

	switch input.CronType {
	case job.JobTypeCollectSource:
		return coverParams[model.CollectSourceBookCron](input.Params)
	case job.JobTypeCollectWebBook:
		return coverParams[model.CollectWebBookCron](input.Params)
	case job.JobTypeBookUpdate:
		return coverParams[model.UpdateBookCron](input.Params)
	case job.JobTypeBookCoverDownload:
		return coverParams[model.DownloadBookCoverCron](input.Params)
	case job.JobTypeDownloadBook:
		return coverParams[model.DownloadBookCron](input.Params)
	case job.JobTypeCacheTagBook:
		return coverParams[model.CacheTagBookCron](input.Params)
	case job.JobTypeCacheCategoryTag:
		return coverParams[model.CacheCategoryTagCron](input.Params)
	case job.JobTypeDemo:
		return coverParams[model.DemoCron](input.Params)
	case job.JobTypeUpdateRankList:
		return coverParams[model.UpdateRankListCron](input.Params)
	default:
		return nil, gerror.New("invalid cron type")
	}
}

func coverParams[T model.StringInterface](params []byte) (T, error) {
	var c T
	err := json.Unmarshal(params, &c)

	return c, gerror.Cause(err)
}

// CleanCache 清理缓存
func (s *sJob) CleanCache(ctx context.Context) error {
	// 移除缓存
	var jobs []entity.Job
	err := dao.Job.Ctx(ctx).Cache(gdb.CacheOption{
		Name:     "jobs",
		Duration: -1,
	}).Where("state = ?", job.JobStateTrue).Scan(&jobs)

	return gerror.Cause(err)
}

// Detail 获取任务详情
func (s *sJob) Detail(ctx context.Context, input model.CronDetailInput) (*entity.Job, error) {
	var c entity.Job
	err := dao.Job.Ctx(ctx).Where("id = ?", input.ID).Scan(&c)
	if err != nil {
		return nil, gerror.Cause(err)
	}

	return &c, nil
}

// Delete 删除任务
func (s *sJob) Delete(ctx context.Context, input model.CronDelInput) error {
	var c entity.Job
	err := dao.Job.Ctx(ctx).Where("id = ?", input.ID).Scan(&c)
	if err != nil {
		return gerror.Cause(err)
	}

	_, err = dao.Job.Ctx(ctx).Where("id = ?", input.ID).Delete()
	if err != nil {
		return gerror.Cause(err)
	}

	if gcron.Search(c.Name) != nil {
		gcron.Remove(c.Name)
	}

	return gerror.Cause(s.CleanCache(ctx))
}
