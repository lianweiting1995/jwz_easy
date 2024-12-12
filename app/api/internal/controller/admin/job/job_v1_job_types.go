package job

import (
	"context"
	"jwz_easy/app/api/internal/const/job"
	"jwz_easy/app/api/internal/helper"
	"jwz_easy/app/api/internal/model"

	v1 "jwz_easy/app/api/admin/job/v1"
)

type TypeItem struct {
	Type   int    `json:"type"`
	Name   string `json:"name"`
	Params any    `json:"params"`
}

// typeItems 任务类型节点
var typeItems = []TypeItem{
	{
		Type: job.JobTypeCollectWebBook,
		Name: "采集指定站点数据",
		Params: model.CollectWebBookCron{
			CollectWebType: model.CollectAll,
		},
	},
	{
		Type:   job.JobTypeCollectSource,
		Name:   "采集源数据",
		Params: model.CollectSourceBookCron{},
	},
	{
		Type:   job.JobTypeBookUpdate,
		Name:   "更新书籍信息",
		Params: model.UpdateBookCron{},
	},
	{
		Type:   job.JobTypeBookCoverDownload,
		Name:   "下载图片",
		Params: model.DownloadBookCoverCron{},
	},
	{
		Type:   job.JobTypeUpdateRankList,
		Name:   "更新推荐列表",
		Params: model.UpdateRankListCron{},
	},
	{
		Type:   job.JobTypeDownloadBook,
		Name:   "下载书籍内容",
		Params: model.DownloadBookCron{},
	},
	{
		Type: job.JobTypeUpdateCategoryNum,
		Name: "更新分类书籍数",
	},
	{
		Type: job.JobTypeCollectCover,
		Name: "封面采集",
	},
	{
		Type: job.JobTypeCacheTagBook,
		Name: "缓存标签下的书籍",
	},
	{
		Type: job.JobTypeCacheCategoryTag,
		Name: "缓存分类标签",
	},
}

func (c *ControllerV1) JobTypes(ctx context.Context, req *v1.JobTypesReq) (res *v1.JobTypesRes, err error) {
	return &v1.JobTypesRes{
		Items: helper.Iterate[TypeItem, v1.JobType](typeItems, func(item TypeItem) v1.JobType {
			return v1.JobType{
				Name:   item.Name,
				Params: item.Params,
				Type:   item.Type,
			}
		}),
	}, nil
}
