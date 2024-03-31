// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package do

import (
	"github.com/gogf/gf/v2/frame/g"
)

// BookCategoryRelation is the golang structure of table book_category_relation for DAO operations like Where/Data.
type BookCategoryRelation struct {
	g.Meta     `orm:"table:book_category_relation, do:true"`
	Id         interface{} //
	BookId     interface{} // book_id
	CategoryId interface{} // category_id
}
