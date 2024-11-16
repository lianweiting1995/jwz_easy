// ==========================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// ==========================================================================

package internal

import (
	"context"

	"github.com/gogf/gf/v2/database/gdb"
	"github.com/gogf/gf/v2/frame/g"
)

// UserReadHistoryDao is the data access object for table user_read_history.
type UserReadHistoryDao struct {
	table   string                 // table is the underlying table name of the DAO.
	group   string                 // group is the database configuration group name of current DAO.
	columns UserReadHistoryColumns // columns contains all the column names of Table for convenient usage.
}

// UserReadHistoryColumns defines and stores column names for table user_read_history.
type UserReadHistoryColumns struct {
	Id               string //
	UserId           string // user.id
	BookId           string // book_id
	SourceId         string // book_source.id
	ReadUrl          string // 阅读的采集站的链接
	ReadChapterIndex string // 阅读的章节位置
	CreatedAt        string //
	UpdatedAt        string //
	DeletedAt        string //
}

// userReadHistoryColumns holds the columns for table user_read_history.
var userReadHistoryColumns = UserReadHistoryColumns{
	Id:               "id",
	UserId:           "user_id",
	BookId:           "book_id",
	SourceId:         "source_id",
	ReadUrl:          "read_url",
	ReadChapterIndex: "read_chapter_index",
	CreatedAt:        "created_at",
	UpdatedAt:        "updated_at",
	DeletedAt:        "deleted_at",
}

// NewUserReadHistoryDao creates and returns a new DAO object for table data access.
func NewUserReadHistoryDao() *UserReadHistoryDao {
	return &UserReadHistoryDao{
		group:   "default",
		table:   "user_read_history",
		columns: userReadHistoryColumns,
	}
}

// DB retrieves and returns the underlying raw database management object of current DAO.
func (dao *UserReadHistoryDao) DB() gdb.DB {
	return g.DB(dao.group)
}

// Table returns the table name of current dao.
func (dao *UserReadHistoryDao) Table() string {
	return dao.table
}

// Columns returns all column names of current dao.
func (dao *UserReadHistoryDao) Columns() UserReadHistoryColumns {
	return dao.columns
}

// Group returns the configuration group name of database of current dao.
func (dao *UserReadHistoryDao) Group() string {
	return dao.group
}

// Ctx creates and returns the Model for current DAO, It automatically sets the context for current operation.
func (dao *UserReadHistoryDao) Ctx(ctx context.Context) *gdb.Model {
	return dao.DB().Model(dao.table).Safe().Ctx(ctx)
}

// Transaction wraps the transaction logic using function f.
// It rollbacks the transaction and returns the error from function f if it returns non-nil error.
// It commits the transaction and returns nil if function f returns nil.
//
// Note that, you should not Commit or Rollback the transaction in function f
// as it is automatically handled by this function.
func (dao *UserReadHistoryDao) Transaction(ctx context.Context, f func(ctx context.Context, tx gdb.TX) error) (err error) {
	return dao.Ctx(ctx).Transaction(ctx, f)
}
