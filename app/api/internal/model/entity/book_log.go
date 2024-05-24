// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package entity

import (
	"github.com/gogf/gf/v2/os/gtime"
)

// BookLog is the golang structure for table book_log.
type BookLog struct {
	Id          uint        `json:"id"           ` //
	BookId      uint        `json:"book_id"      ` // book_id
	Pv          uint        `json:"pv"           ` // 点击率
	Date        string      `json:"date"         ` // 日期
	Hour        string      `json:"hour"         ` // 时
	Source      int         `json:"source"       ` // 来源：1=本站,2=外站
	AnalysisUrl string      `json:"analysis_url" ` // 统计来源
	CreatedAt   *gtime.Time `json:"created_at"   ` //
	UpdatedAt   *gtime.Time `json:"updated_at"   ` //
	DeletedAt   *gtime.Time `json:"deleted_at"   ` //
}
