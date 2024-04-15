// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package do

import (
	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/os/gtime"
)

// BookLog is the golang structure of table book_log for DAO operations like Where/Data.
type BookLog struct {
	g.Meta      `orm:"table:book_log, do:true"`
	Id          interface{} //
	BookId      interface{} // book_id
	Pv          interface{} // 点击率
	Date        interface{} // 日期
	Hour        interface{} // 时
	Source      interface{} // 来源：1=本站,2=外站
	AnalysisUrl interface{} // 统计来源
	CreatedAt   *gtime.Time //
	UpdatedAt   *gtime.Time //
	DeletedAt   *gtime.Time //
}
