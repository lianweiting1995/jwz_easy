// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package do

import (
	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/os/gtime"
)

// Author is the golang structure of table author for DAO operations like Where/Data.
type Author struct {
	g.Meta         `orm:"table:author, do:true"`
	Id             interface{} //
	Name           interface{} // 名称
	LastUpdateDate *gtime.Time // 作者最近更新的时间
	CreatedAt      *gtime.Time //
	UpdatedAt      *gtime.Time //
	DeletedAt      *gtime.Time //
}
