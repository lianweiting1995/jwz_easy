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

type CollectCoverCron struct {
}

func (c CollectCoverCron) String() (string, error) {
	return getString[CollectCoverCron](c)
}

type UpdateBookCron struct {
}

func (u UpdateBookCron) String() (string, error) {
	return getString[UpdateBookCron](u)
}

type stringInterface interface {
	CollectSourceBookCron | CollectWebBookCron | CollectCoverCron | UpdateBookCron
}

func getString[T stringInterface](obj T) (string, error) {
	data, err := json.Marshal(obj)
	if err != nil {
		return "", err
	}

	return string(data), err
}
