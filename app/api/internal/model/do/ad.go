// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package do

import (
	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/os/gtime"
)

// Ad is the golang structure of table ad for DAO operations like Where/Data.
type Ad struct {
	g.Meta    `orm:"table:ad, do:true"`
	Id        interface{} //
	Title     interface{} //
	Desc      interface{} // 详情
	Link      interface{} //
	Cover     interface{} //
	Type      interface{} // 类型：1=首页滚动,2=详情,3=内容,4=弹窗
	Rule      interface{} // 广告规则
	Tags      interface{} // 广告标签
	ExpireAt  *gtime.Time // 有效时长
	CreatedAt *gtime.Time //
	UpdatedAt *gtime.Time //
	DeletedAt *gtime.Time //
	Target    interface{} // 跳转方式：1=内部跳转,2=外部跳转,3=拉起小窗口
}
