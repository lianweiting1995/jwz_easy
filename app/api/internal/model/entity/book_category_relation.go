// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package entity

// BookCategoryRelation is the golang structure for table book_category_relation.
type BookCategoryRelation struct {
	Id         uint `json:"id"          orm:"id"          ` //
	BookId     uint `json:"book_id"     orm:"book_id"     ` // book_id
	CategoryId uint `json:"category_id" orm:"category_id" ` // category_id
}
