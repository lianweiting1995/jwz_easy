package cron

import (
	"context"

	"github.com/gogf/gf/v2/frame/g"

	"jwz_easy/app/api/internal/const/job"
	"jwz_easy/app/api/internal/dao"
	"jwz_easy/app/api/internal/model/do"
)

type ICron interface {
	Handle(ctx context.Context)
	SetName(name string) ICron
	SetType(t int) ICron
	SetParams(s string) ICron
}

type IHandle interface {
	Exec(ctx context.Context) (err error)
	SetParams(params CronParams)
}

type Config struct {
	Name    string
	JobType int
	Params  string
	Exec    IHandle
}

type CronParams struct {
	Name    string
	JobType int
	Params  string
}

func (cp *CronParams) SetParams(params CronParams) {
	cp.JobType = params.JobType
	cp.Name = params.Name
	cp.Params = params.Params
}

func (c *Config) Handle(ctx context.Context) {
	log := do.JobLog{
		Name:   c.Name,
		Type:   c.JobType,
		Status: job.JobLogStatusHanding,
	}
	if c.Params != "" {
		log.Params = c.Params
	}
	id, err := dao.JobLog.Ctx(ctx).InsertAndGetId(log)
	if err != nil {
		g.Log("cron").Errorf(ctx, "start [%s] cron failed! %+v", c.Name, err)
		return
	}
	c.Exec.SetParams(CronParams{
		Name:    c.Name,
		Params:  c.Params,
		JobType: c.JobType,
	})
	err = c.Exec.Exec(ctx)
	if err != nil {
		_, err = dao.JobLog.Ctx(ctx).Where("id = ?", id).Update(do.JobLog{
			Status: job.JobLogStatusFailed,
			Failed: err.Error(),
		})
	} else {
		_, err = dao.JobLog.Ctx(ctx).Where("id = ?", id).Update(do.JobLog{
			Status: job.JobLogStatusSuccess,
		})
	}
	if err != nil {
		g.Log("cron").Errorf(ctx, "cron handle failed! %+v", err)
	}
}

func (c *Config) SetName(name string) ICron {
	c.Name = name

	return c
}

func (c *Config) SetType(t int) ICron {
	c.JobType = t

	return c
}

func (c *Config) SetParams(params string) ICron {
	c.Params = params

	return c
}
