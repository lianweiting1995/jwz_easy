// ==========================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// ==========================================================================

package internal

import (
	"context"

	"github.com/gogf/gf/v2/database/gdb"
	"github.com/gogf/gf/v2/frame/g"
)

// UserCollectBookDao is the data access object for table user_collect_book.
type UserCollectBookDao struct {
	table   string                 // table is the underlying table name of the DAO.
	group   string                 // group is the database configuration group name of current DAO.
	columns UserCollectBookColumns // columns contains all the column names of Table for convenient usage.
}

// UserCollectBookColumns defines and stores column names for table user_collect_book.
type UserCollectBookColumns struct {
	Id                  string //
	BookId              string // 书籍ID
	Uid                 string // 用户ID
	LastReadIndex       string // 最后阅读的位置
	LastReadChapterName string // 最后阅读的章节名称
	LastReadAt          string // 最后阅读时间
	CreatedAt           string //
	DeletedAt           string //
}

// userCollectBookColumns holds the columns for table user_collect_book.
var userCollectBookColumns = UserCollectBookColumns{
	Id:                  "id",
	BookId:              "book_id",
	Uid:                 "uid",
	LastReadIndex:       "last_read_index",
	LastReadChapterName: "last_read_chapter_name",
	LastReadAt:          "last_read_at",
	CreatedAt:           "created_at",
	DeletedAt:           "deleted_at",
}

// NewUserCollectBookDao creates and returns a new DAO object for table data access.
func NewUserCollectBookDao() *UserCollectBookDao {
	return &UserCollectBookDao{
		group:   "default",
		table:   "user_collect_book",
		columns: userCollectBookColumns,
	}
}

// DB retrieves and returns the underlying raw database management object of current DAO.
func (dao *UserCollectBookDao) DB() gdb.DB {
	return g.DB(dao.group)
}

// Table returns the table name of current dao.
func (dao *UserCollectBookDao) Table() string {
	return dao.table
}

// Columns returns all column names of current dao.
func (dao *UserCollectBookDao) Columns() UserCollectBookColumns {
	return dao.columns
}

// Group returns the configuration group name of database of current dao.
func (dao *UserCollectBookDao) Group() string {
	return dao.group
}

// Ctx creates and returns the Model for current DAO, It automatically sets the context for current operation.
func (dao *UserCollectBookDao) Ctx(ctx context.Context) *gdb.Model {
	return dao.DB().Model(dao.table).Safe().Ctx(ctx)
}

// Transaction wraps the transaction logic using function f.
// It rollbacks the transaction and returns the error from function f if it returns non-nil error.
// It commits the transaction and returns nil if function f returns nil.
//
// Note that, you should not Commit or Rollback the transaction in function f
// as it is automatically handled by this function.
func (dao *UserCollectBookDao) Transaction(ctx context.Context, f func(ctx context.Context, tx gdb.TX) error) (err error) {
	return dao.Ctx(ctx).Transaction(ctx, f)
}
