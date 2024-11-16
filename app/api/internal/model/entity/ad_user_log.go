// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package entity

import (
	"github.com/gogf/gf/v2/os/gtime"
)

// AdUserLog is the golang structure for table ad_user_log.
type AdUserLog struct {
	Id        uint        `json:"id"         ` //
	AdId      uint        `json:"ad_id"      ` // ad.id
	Pv        uint        `json:"pv"         ` // 点击量
	Uid       uint        `json:"uid"        ` // 用户ID
	CreatedAt *gtime.Time `json:"created_at" ` //
	UpdatedAt *gtime.Time `json:"updated_at" ` //
	DeletedAt *gtime.Time `json:"deleted_at" ` //
}
