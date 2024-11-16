// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package entity

// CollectWebAnalysis is the golang structure for table collect_web_analysis.
type CollectWebAnalysis struct {
	Id           uint64 `json:"id"             ` //
	CollectWebId uint   `json:"collect_web_id" ` // collect_web.id
	Date         string `json:"date"           ` // 日期
	Count        uint   `json:"count"          ` // 次数
	FailedCount  uint   `json:"failed_count"   ` // 失败次数
}
