// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package do

import (
	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/os/gtime"
)

// AdAnalysis is the golang structure of table ad_analysis for DAO operations like Where/Data.
type AdAnalysis struct {
	g.Meta    `orm:"table:ad_analysis, do:true"`
	Id        interface{} //
	AdId      interface{} // ad.id
	Ip        interface{} // 浏览IP
	Country   interface{} // 国家
	Pv        interface{} // 点击率
	Date      interface{} // 日期
	Hour      interface{} // 时
	CreatedAt *gtime.Time //
	UpdatedAt *gtime.Time //
	DeletedAt *gtime.Time //
}
