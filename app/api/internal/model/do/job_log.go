// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package do

import (
	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/os/gtime"
)

// JobLog is the golang structure of table job_log for DAO operations like Where/Data.
type JobLog struct {
	g.Meta    `orm:"table:job_log, do:true"`
	Id        interface{} // ID
	Name      interface{} // 任务名称
	Type      interface{} // 任务类型：1=站点书采集,2=书籍采集,3=封面采集,4=书籍更新
	Params    interface{} // 参数
	Status    interface{} // 执行状态：1=执行中,2=执行失败,3=执行成功
	Failed    interface{} // 失败原因
	CreatedAt *gtime.Time //
	UpdatedAt *gtime.Time //
}
