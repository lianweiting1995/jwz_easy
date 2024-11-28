// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package entity

// SystemUi is the golang structure for table system_ui.
type SystemUi struct {
	Id      uint   `json:"id"      orm:"id"      ` // ID
	Title   string `json:"title"   orm:"title"   ` // 标题
	Weight  int    `json:"weight"  orm:"weight"  ` // 权重
	Type    uint   `json:"type"    orm:"type"    ` // 类型：1=首页icon;2=广告script链接;3=友链
	Disable int    `json:"disable" orm:"disable" ` // 开关：1=启用,2=关闭
	Config  string `json:"config"  orm:"config"  ` // 配置项
}
