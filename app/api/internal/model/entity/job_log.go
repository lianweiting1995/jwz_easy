// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package entity

import (
	"github.com/gogf/gf/v2/os/gtime"
)

// JobLog is the golang structure for table job_log.
type JobLog struct {
	Id        uint        `json:"id"         ` // ID
	Name      string      `json:"name"       ` // 任务名称
	Type      uint        `json:"type"       ` // 任务类型：1=站点书采集,2=书籍采集,3=封面采集,4=书籍更新
	Params    string      `json:"params"     ` // 参数
	Status    int         `json:"status"     ` // 执行状态：1=执行中,2=执行失败,3=执行成功
	Failed    string      `json:"failed"     ` // 失败原因
	CreatedAt *gtime.Time `json:"created_at" ` //
	UpdatedAt *gtime.Time `json:"updated_at" ` //
}
