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

type CollectSourceBookCron struct {
	StartIndex int `json:"start_index"`
	EndIndex   int `json:"end_index"`
}

func (c CollectSourceBookCron) String() (string, error) {
	return getString[CollectSourceBookCron](c)
}

type CollectWebBookCron struct {
	CollectWebId int    `json:"collect_web_id"`
	StartIndex   int    `json:"start_index"`
	EndIndex     int    `json:"end_index"`
	TemplateUrl  string `json:"template_url"`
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

type stringInterface interface {
	CollectSourceBookCron | CollectWebBookCron | UpdateBookCron | DownloadBookCoverCron | UpdateRankListCron | DownloadBookCron
}

func getString[T stringInterface](obj T) (string, error) {
	data, err := json.Marshal(obj)
	if err != nil {
		return "", err
	}

	return string(data), err
}
