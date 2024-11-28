// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package entity

// CollectBookAnalysis is the golang structure for table collect_book_analysis.
type CollectBookAnalysis struct {
	Id           uint64 `json:"id"             orm:"id"             ` //
	CollectWebId uint   `json:"collect_web_id" orm:"collect_web_id" ` // collect_web.id
	Date         string `json:"date"           orm:"date"           ` // 日期
	Count        uint   `json:"count"          orm:"count"          ` // 采集的书籍数
}
