// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package entity

import (
	"github.com/gogf/gf/v2/os/gtime"
)

// Category is the golang structure for table category.
type Category struct {
	Id        uint        `json:"id"         ` //
	Pid       int         `json:"pid"        ` // 上级ID
	SourceId  uint        `json:"source_id"  ` // 来源ID
	Sex       int         `json:"sex"        ` // 频道：1=男频;2=女频
	Name      string      `json:"name"       ` //
	Icon      string      `json:"icon"       ` // 分类图标
	Number    uint        `json:"number"     ` // 书籍数量
	CreatedAt *gtime.Time `json:"created_at" ` //
	UpdatedAt *gtime.Time `json:"updated_at" ` //
	DeletedAt *gtime.Time `json:"deleted_at" ` //
}
