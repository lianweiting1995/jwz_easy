// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package do

import (
	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/os/gtime"
)

// AdUserLog is the golang structure of table ad_user_log for DAO operations like Where/Data.
type AdUserLog struct {
	g.Meta    `orm:"table:ad_user_log, do:true"`
	Id        interface{} //
	AdId      interface{} // ad.id
	Pv        interface{} // 点击量
	Uid       interface{} // 用户ID
	CreatedAt *gtime.Time //
	UpdatedAt *gtime.Time //
	DeletedAt *gtime.Time //
}
