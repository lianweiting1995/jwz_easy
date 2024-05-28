// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package entity

import (
	"github.com/gogf/gf/v2/os/gtime"
)

// BookLog is the golang structure for table book_log.
type BookLog struct {
	Id          uint        `json:"id"           orm:"id"           ` //
	BookId      uint        `json:"book_id"      orm:"book_id"      ` // book_id
	Pv          uint        `json:"pv"           orm:"pv"           ` // 点击率
	Date        string      `json:"date"         orm:"date"         ` // 日期
	Hour        string      `json:"hour"         orm:"hour"         ` // 时
	Source      int         `json:"source"       orm:"source"       ` // 来源：1=本站,2=外站
	AnalysisUrl string      `json:"analysis_url" orm:"analysis_url" ` // 统计来源
	CreatedAt   *gtime.Time `json:"created_at"   orm:"created_at"   ` //
	UpdatedAt   *gtime.Time `json:"updated_at"   orm:"updated_at"   ` //
	DeletedAt   *gtime.Time `json:"deleted_at"   orm:"deleted_at"   ` //
}
