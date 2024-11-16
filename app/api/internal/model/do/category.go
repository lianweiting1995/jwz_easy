// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package do

import (
	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/os/gtime"
)

// Category is the golang structure of table category for DAO operations like Where/Data.
type Category struct {
	g.Meta    `orm:"table:category, do:true"`
	Id        interface{} //
	Pid       interface{} // 上级ID
	SourceId  interface{} // 来源ID
	Sex       interface{} // 频道：1=男频;2=女频
	Name      interface{} //
	Icon      interface{} // 分类图标
	Number    interface{} // 书籍数量
	CreatedAt *gtime.Time //
	UpdatedAt *gtime.Time //
	DeletedAt *gtime.Time //
}
