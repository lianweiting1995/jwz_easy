// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package entity

import (
	"github.com/gogf/gf/v2/os/gtime"
)

// Author is the golang structure for table author.
type Author struct {
	Id             uint        `json:"id"               orm:"id"               ` //
	Name           string      `json:"name"             orm:"name"             ` // 名称
	LastUpdateDate *gtime.Time `json:"last_update_date" orm:"last_update_date" ` // 作者最近更新的时间
	CreatedAt      *gtime.Time `json:"created_at"       orm:"created_at"       ` //
	UpdatedAt      *gtime.Time `json:"updated_at"       orm:"updated_at"       ` //
	DeletedAt      *gtime.Time `json:"deleted_at"       orm:"deleted_at"       ` //
}
