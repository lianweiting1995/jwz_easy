// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package do

import (
	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/os/gtime"
)

// CollectWeb is the golang structure of table collect_web for DAO operations like Where/Data.
type CollectWeb struct {
	g.Meta      `orm:"table:collect_web, do:true"`
	Id          interface{} //
	Name        interface{} // 站址名称
	Domain      interface{} // 域名
	Rule        interface{} // 采集规则
	CustomRules interface{} // 自定义规则
	Status      interface{} // 站点状态：1=正常使用,2=已停用,
	IsUseProxy  interface{} // 是否使用代理：1=使用,2=不使用
	Scheme      interface{} // 协议
	Weight      interface{} // 权重
	MaxNumber   interface{} // 最大的ID数
	IsShowList  interface{} // 当前的站点数据是否展示在列表里：1=展示,2=不展示
	DemoUrl     interface{} // 测试链接
	CollectType interface{} // 采集类型：1=单页采集，2=拆分采集
	CreatedAt   *gtime.Time //
	UpdatedAt   *gtime.Time //
	DeletedAt   *gtime.Time //
}
