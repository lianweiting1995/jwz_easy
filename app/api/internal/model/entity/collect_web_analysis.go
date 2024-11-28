// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package entity

// CollectWebAnalysis is the golang structure for table collect_web_analysis.
type CollectWebAnalysis struct {
	Id           uint64 `json:"id"             orm:"id"             ` //
	CollectWebId uint   `json:"collect_web_id" orm:"collect_web_id" ` // collect_web.id
	Date         string `json:"date"           orm:"date"           ` // 日期
	Count        uint   `json:"count"          orm:"count"          ` // 次数
	FailedCount  uint   `json:"failed_count"   orm:"failed_count"   ` // 失败次数
}
