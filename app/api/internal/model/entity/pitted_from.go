// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package entity

// PittedFrom is the golang structure for table pitted_from.
type PittedFrom struct {
	Id     uint   `json:"id"     orm:"id"     ` // ID
	Info   string `json:"info"   orm:"info"   ` // 附属信息
	Source int    `json:"source" orm:"source" ` // 来源：1=百度,2=bing,3=google
}
