// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package entity

import (
	"github.com/gogf/gf/v2/os/gtime"
)

// Job is the golang structure for table job.
type Job struct {
	Id        uint        `json:"id"         orm:"id"         ` // ID
	Name      string      `json:"name"       orm:"name"       ` // 任务名称
	Desc      string      `json:"desc"       orm:"desc"       ` // 备注
	Type      uint        `json:"type"       orm:"type"       ` // 任务类型：1=站点书采集,2=书籍采集,3=封面采集,4=书籍更新
	Params    string      `json:"params"     orm:"params"     ` // 参数
	State     uint        `json:"state"      orm:"state"      ` // 任务状态：0=关闭,1=开启
	RunTime   string      `json:"run_time"   orm:"run_time"   ` // 执行间隔
	CreatedAt *gtime.Time `json:"created_at" orm:"created_at" ` //
	UpdatedAt *gtime.Time `json:"updated_at" orm:"updated_at" ` //
}
