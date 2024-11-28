// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package entity

import (
	"github.com/gogf/gf/v2/os/gtime"
)

// SearchHistory is the golang structure for table search_history.
type SearchHistory struct {
	Id        uint        `json:"id"         orm:"id"         ` // ID
	Keyword   string      `json:"keyword"    orm:"keyword"    ` // 检索的关键字
	Uid       int         `json:"uid"        orm:"uid"        ` // 检索的用户ID
	Number    int         `json:"number"     orm:"number"     ` // 检索次数
	UpdatedAt *gtime.Time `json:"updated_at" orm:"updated_at" ` //
	CreatedAt *gtime.Time `json:"created_at" orm:"created_at" ` //
}
