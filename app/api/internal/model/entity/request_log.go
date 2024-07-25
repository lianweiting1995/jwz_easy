// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package entity

// RequestLog is the golang structure for table request_log.
type RequestLog struct {
	Id     uint64 `json:"id"     ` //
	Ip     string `json:"ip"     ` // IP
	Uid    uint64 `json:"uid"    ` // 用户ID
	Host   string `json:"host"   ` // 来源域名
	Year   string `json:"year"   ` // 年
	Month  string `json:"month"  ` // 月
	Day    string `json:"day"    ` // 日
	Number uint   `json:"number" ` // 请求次数
}
