// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package entity

import (
	"github.com/gogf/gf/v2/os/gtime"
)

// CollectWeb is the golang structure for table collect_web.
type CollectWeb struct {
	Id          uint        `json:"id"           orm:"id"           ` //
	Name        string      `json:"name"         orm:"name"         ` // 站址名称
	Domain      string      `json:"domain"       orm:"domain"       ` // 域名
	Rule        string      `json:"rule"         orm:"rule"         ` // 采集规则
	CustomRules string      `json:"custom_rules" orm:"custom_rules" ` // 自定义规则
	Status      int         `json:"status"       orm:"status"       ` // 站点状态：1=正常使用,2=已停用,
	IsUseProxy  int         `json:"is_use_proxy" orm:"is_use_proxy" ` // 是否使用代理：1=使用,2=不使用
	Scheme      string      `json:"scheme"       orm:"scheme"       ` // 协议
	Weight      int         `json:"weight"       orm:"weight"       ` // 权重
	MaxNumber   int         `json:"max_number"   orm:"max_number"   ` // 最大的ID数
	IsShowList  int         `json:"is_show_list" orm:"is_show_list" ` // 当前的站点数据是否展示在列表里：1=展示,2=不展示
	DemoUrl     string      `json:"demo_url"     orm:"demo_url"     ` // 测试链接
	CollectType int         `json:"collect_type" orm:"collect_type" ` // 采集类型：1=单页采集，2=拆分采集
	CreatedAt   *gtime.Time `json:"created_at"   orm:"created_at"   ` //
	UpdatedAt   *gtime.Time `json:"updated_at"   orm:"updated_at"   ` //
	DeletedAt   *gtime.Time `json:"deleted_at"   orm:"deleted_at"   ` //
}
