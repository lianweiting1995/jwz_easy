// ==========================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// ==========================================================================

package internal

import (
	"context"

	"github.com/gogf/gf/v2/database/gdb"
	"github.com/gogf/gf/v2/frame/g"
)

// BookCategoryRelationDao is the data access object for table book_category_relation.
type BookCategoryRelationDao struct {
	table   string                      // table is the underlying table name of the DAO.
	group   string                      // group is the database configuration group name of current DAO.
	columns BookCategoryRelationColumns // columns contains all the column names of Table for convenient usage.
}

// BookCategoryRelationColumns defines and stores column names for table book_category_relation.
type BookCategoryRelationColumns struct {
	Id         string //
	BookId     string // book_id
	CategoryId string // category_id
}

// bookCategoryRelationColumns holds the columns for table book_category_relation.
var bookCategoryRelationColumns = BookCategoryRelationColumns{
	Id:         "id",
	BookId:     "book_id",
	CategoryId: "category_id",
}

// NewBookCategoryRelationDao creates and returns a new DAO object for table data access.
func NewBookCategoryRelationDao() *BookCategoryRelationDao {
	return &BookCategoryRelationDao{
		group:   "default",
		table:   "book_category_relation",
		columns: bookCategoryRelationColumns,
	}
}

// DB retrieves and returns the underlying raw database management object of current DAO.
func (dao *BookCategoryRelationDao) DB() gdb.DB {
	return g.DB(dao.group)
}

// Table returns the table name of current dao.
func (dao *BookCategoryRelationDao) Table() string {
	return dao.table
}

// Columns returns all column names of current dao.
func (dao *BookCategoryRelationDao) Columns() BookCategoryRelationColumns {
	return dao.columns
}

// Group returns the configuration group name of database of current dao.
func (dao *BookCategoryRelationDao) Group() string {
	return dao.group
}

// Ctx creates and returns the Model for current DAO, It automatically sets the context for current operation.
func (dao *BookCategoryRelationDao) Ctx(ctx context.Context) *gdb.Model {
	return dao.DB().Model(dao.table).Safe().Ctx(ctx)
}

// Transaction wraps the transaction logic using function f.
// It rollbacks the transaction and returns the error from function f if it returns non-nil error.
// It commits the transaction and returns nil if function f returns nil.
//
// Note that, you should not Commit or Rollback the transaction in function f
// as it is automatically handled by this function.
func (dao *BookCategoryRelationDao) Transaction(ctx context.Context, f func(ctx context.Context, tx gdb.TX) error) (err error) {
	return dao.Ctx(ctx).Transaction(ctx, f)
}
