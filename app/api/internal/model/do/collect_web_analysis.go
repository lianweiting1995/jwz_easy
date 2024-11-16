// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package do

import (
	"github.com/gogf/gf/v2/frame/g"
)

// CollectWebAnalysis is the golang structure of table collect_web_analysis for DAO operations like Where/Data.
type CollectWebAnalysis struct {
	g.Meta       `orm:"table:collect_web_analysis, do:true"`
	Id           interface{} //
	CollectWebId interface{} // collect_web.id
	Date         interface{} // 日期
	Count        interface{} // 次数
	FailedCount  interface{} // 失败次数
}
