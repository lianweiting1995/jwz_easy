package model

import (
	"encoding/json"
)

type JobOutput struct {
	Jobs []Job
}

type Job struct {
	Name    string
	Runtime string
	Type    int
	Params  string
}

type ICron interface {
	String() (string, error)
}

type CreateJobInput struct {
	Name    string
	State   int
	Type    int
	Desc    string
	Params  ICron
	Runtime string
}

type UpdateJobInput struct {
	Id      uint
	Name    string
	State   int
	Type    int
	Desc    string
	Params  ICron
	Runtime string
}

type UpdateJobOutput struct {
}

type DemoCron struct {
	Demo string `json:"demo"`
}

func (c DemoCron) String() (string, error) {
	return getString[DemoCron](c)
}

type CollectSourceBookCron struct {
	StartIndex int `json:"start_index"`
	EndIndex   int `json:"end_index"`
}

func (c CollectSourceBookCron) String() (string, error) {
	return getString[CollectSourceBookCron](c)
}

type CollectWebBookCron struct {
	CollectWebId   int         `json:"collect_web_id"`
	StartIndex     int         `json:"start_index"`
	EndIndex       int         `json:"end_index"`
	TemplateUrl    string      `json:"template_url"`
	DescUrl        string      `json:"desc_url"`
	ChapterUrl     string      `json:"chapter_url"`
	CollectWebType CollectType `json:"collect_web_type"`
}

func (c CollectWebBookCron) String() (string, error) {
	return getString[CollectWebBookCron](c)
}

type UpdateBookCron struct {
	StartId uint   `json:"start_id"`
	EndId   uint   `json:"end_id"`
	Ids     []uint `json:"ids"`
}

func (u UpdateBookCron) String() (string, error) {
	return getString[UpdateBookCron](u)
}

type DownloadBookCoverCron struct {
	StartId uint `json:"start_id"`
	EndId   uint `json:"end_id"`
}

func (c DownloadBookCoverCron) String() (string, error) {
	return getString[DownloadBookCoverCron](c)
}

type UpdateRankListCron struct {
	Items  []string `json:"items"`
	Number int      `json:"number"`
}

func (c UpdateRankListCron) String() (string, error) {
	return getString[UpdateRankListCron](c)
}

type DownloadBookCron struct {
	StartId uint `json:"start_id"`
	EndId   uint `json:"end_id"`
}

func (c DownloadBookCron) String() (string, error) {
	return getString[DownloadBookCron](c)
}

type CacheTagBookCron struct {
	Sex int `json:"sex"` // 缓存的性别
}

func (c CacheTagBookCron) String() (string, error) {
	return getString[CacheTagBookCron](c)
}

type CacheCategoryTagCron struct {
	Sex int `json:"sex"` // 性别
}

func (c CacheCategoryTagCron) String() (string, error) {
	return getString[CacheCategoryTagCron](c)
}

type StringInterface interface {
	CollectSourceBookCron | CollectWebBookCron | UpdateBookCron | DownloadBookCoverCron | UpdateRankListCron |
		DownloadBookCron | CacheTagBookCron | CacheCategoryTagCron | DemoCron
}

func getString[T StringInterface](obj T) (string, error) {
	data, err := json.Marshal(obj)
	if err != nil {
		return "", err
	}

	return string(data), err
}

type PushJobInput struct {
	Type   int    `json:"type"`   // 任务类型
	Params ICron  `json:"params"` // 任务参数
	Name   string `json:"name"`   // 执行名称
}

type GetCronParamsInput struct {
	CronType int
	Params   []byte
}

type CronDetailInput struct {
	ID uint
}

type CronDelInput struct {
	ID uint
}
