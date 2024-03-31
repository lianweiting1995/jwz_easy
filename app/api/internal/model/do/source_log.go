// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package do

import (
	"github.com/gogf/gf/v2/frame/g"
)

// SourceLog is the golang structure of table source_log for DAO operations like Where/Data.
type SourceLog struct {
	g.Meta        `orm:"table:source_log, do:true"`
	Id            interface{} //
	BookId        interface{} // book_id
	SourceId      interface{} // book_source.id
	CollectNumber interface{} // 采集数量
	Date          interface{} // 日期
}
