// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package entity

// RequestLog is the golang structure for table request_log.
type RequestLog struct {
	Id     uint64 `json:"id"     orm:"id"     ` //
	Ip     string `json:"ip"     orm:"ip"     ` // IP
	Uid    uint64 `json:"uid"    orm:"uid"    ` // 用户ID
	Host   string `json:"host"   orm:"host"   ` // 来源域名
	Year   string `json:"year"   orm:"year"   ` // 年
	Month  string `json:"month"  orm:"month"  ` // 月
	Day    string `json:"day"    orm:"day"    ` // 日
	Number uint   `json:"number" orm:"number" ` // 请求次数
}
