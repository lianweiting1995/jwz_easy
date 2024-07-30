// ==========================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// ==========================================================================

package internal

import (
	"context"

	"github.com/gogf/gf/v2/database/gdb"
	"github.com/gogf/gf/v2/frame/g"
)

// BookFeedbackDao is the data access object for table book_feedback.
type BookFeedbackDao struct {
	table   string              // table is the underlying table name of the DAO.
	group   string              // group is the database configuration group name of current DAO.
	columns BookFeedbackColumns // columns contains all the column names of Table for convenient usage.
}

// BookFeedbackColumns defines and stores column names for table book_feedback.
type BookFeedbackColumns struct {
	Id         string //
	Ip         string //
	Uid        string //
	Content    string // 反馈内容
	HandleBack string // 处理备注
	Status     string // 处理状态：1=待处理,2=已处理,3=暂不处理
	BookId     string // 关联的书籍ID
	CreatedAt  string //
	UpdatedAt  string //
}

// bookFeedbackColumns holds the columns for table book_feedback.
var bookFeedbackColumns = BookFeedbackColumns{
	Id:         "id",
	Ip:         "ip",
	Uid:        "uid",
	Content:    "content",
	HandleBack: "handle_back",
	Status:     "status",
	BookId:     "book_id",
	CreatedAt:  "created_at",
	UpdatedAt:  "updated_at",
}

// NewBookFeedbackDao creates and returns a new DAO object for table data access.
func NewBookFeedbackDao() *BookFeedbackDao {
	return &BookFeedbackDao{
		group:   "default",
		table:   "book_feedback",
		columns: bookFeedbackColumns,
	}
}

// DB retrieves and returns the underlying raw database management object of current DAO.
func (dao *BookFeedbackDao) DB() gdb.DB {
	return g.DB(dao.group)
}

// Table returns the table name of current dao.
func (dao *BookFeedbackDao) Table() string {
	return dao.table
}

// Columns returns all column names of current dao.
func (dao *BookFeedbackDao) Columns() BookFeedbackColumns {
	return dao.columns
}

// Group returns the configuration group name of database of current dao.
func (dao *BookFeedbackDao) Group() string {
	return dao.group
}

// Ctx creates and returns the Model for current DAO, It automatically sets the context for current operation.
func (dao *BookFeedbackDao) Ctx(ctx context.Context) *gdb.Model {
	return dao.DB().Model(dao.table).Safe().Ctx(ctx)
}

// Transaction wraps the transaction logic using function f.
// It rollbacks the transaction and returns the error from function f if it returns non-nil error.
// It commits the transaction and returns nil if function f returns nil.
//
// Note that, you should not Commit or Rollback the transaction in function f
// as it is automatically handled by this function.
func (dao *BookFeedbackDao) Transaction(ctx context.Context, f func(ctx context.Context, tx gdb.TX) error) (err error) {
	return dao.Ctx(ctx).Transaction(ctx, f)
}
