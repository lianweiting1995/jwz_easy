// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package entity

import (
	"github.com/gogf/gf/v2/os/gtime"
)

// Category is the golang structure for table category.
type Category struct {
	Id        uint        `json:"id"         orm:"id"         ` //
	Pid       int         `json:"pid"        orm:"pid"        ` // 上级ID
	SourceId  uint        `json:"source_id"  orm:"source_id"  ` // 来源ID
	Sex       int         `json:"sex"        orm:"sex"        ` // 频道：1=男频;2=女频
	Name      string      `json:"name"       orm:"name"       ` //
	Icon      string      `json:"icon"       orm:"icon"       ` // 分类图标
	Number    uint        `json:"number"     orm:"number"     ` // 书籍数量
	CreatedAt *gtime.Time `json:"created_at" orm:"created_at" ` //
	UpdatedAt *gtime.Time `json:"updated_at" orm:"updated_at" ` //
	DeletedAt *gtime.Time `json:"deleted_at" orm:"deleted_at" ` //
}
