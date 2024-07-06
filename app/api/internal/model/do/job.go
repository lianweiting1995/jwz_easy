// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package do

import (
	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/os/gtime"
)

// Job is the golang structure of table job for DAO operations like Where/Data.
type Job struct {
	g.Meta    `orm:"table:job, do:true"`
	Id        interface{} // ID
	Name      interface{} // 任务名称
	Desc      interface{} // 备注
	Type      interface{} // 任务类型：1=站点书采集,2=书籍采集,3=封面采集,4=书籍更新
	Params    interface{} // 参数
	State     interface{} // 任务状态：0=关闭,1=开启
	RunTime   interface{} // 执行间隔
	CreatedAt *gtime.Time //
	UpdatedAt *gtime.Time //
}
