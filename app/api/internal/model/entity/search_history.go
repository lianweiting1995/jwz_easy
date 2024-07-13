// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package entity

import (
	"github.com/gogf/gf/v2/os/gtime"
)

// SearchHistory is the golang structure for table search_history.
type SearchHistory struct {
	Id        uint        `json:"id"         ` // ID
	Key       string      `json:"key"        ` //
	Uid       int         `json:"uid"        ` // 检索的用户ID
	Number    int         `json:"number"     ` // 检索次数
	UpdatedAt *gtime.Time `json:"updated_at" ` //
	CreatedAt *gtime.Time `json:"created_at" ` //
}
