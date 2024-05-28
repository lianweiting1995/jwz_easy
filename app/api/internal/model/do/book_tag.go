// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package do

import (
	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/os/gtime"
)

// BookTag is the golang structure of table book_tag for DAO operations like Where/Data.
type BookTag struct {
	g.Meta       `orm:"table:book_tag, do:true"`
	Id           interface{} //
	Name         interface{} //
	SearchNumber interface{} // 检索次数
	CreatedAt    *gtime.Time //
	UpdatedAt    *gtime.Time //
	DeletedAt    *gtime.Time //
}
