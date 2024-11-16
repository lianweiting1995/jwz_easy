// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package do

import (
	"github.com/gogf/gf/v2/frame/g"
)

// CollectBookAnalysis is the golang structure of table collect_book_analysis for DAO operations like Where/Data.
type CollectBookAnalysis struct {
	g.Meta       `orm:"table:collect_book_analysis, do:true"`
	Id           interface{} //
	CollectWebId interface{} // collect_web.id
	Date         interface{} // 日期
	Count        interface{} // 采集的书籍数
}
