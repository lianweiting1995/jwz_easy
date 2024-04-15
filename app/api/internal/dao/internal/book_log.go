// ==========================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// ==========================================================================

package internal

import (
	"context"

	"github.com/gogf/gf/v2/database/gdb"
	"github.com/gogf/gf/v2/frame/g"
)

// BookLogDao is the data access object for table book_log.
type BookLogDao struct {
	table   string         // table is the underlying table name of the DAO.
	group   string         // group is the database configuration group name of current DAO.
	columns BookLogColumns // columns contains all the column names of Table for convenient usage.
}

// BookLogColumns defines and stores column names for table book_log.
type BookLogColumns struct {
	Id          string //
	BookId      string // book_id
	Pv          string // 点击率
	Date        string // 日期
	Hour        string // 时
	Source      string // 来源：1=本站,2=外站
	AnalysisUrl string // 统计来源
	CreatedAt   string //
	UpdatedAt   string //
	DeletedAt   string //
}

// bookLogColumns holds the columns for table book_log.
var bookLogColumns = BookLogColumns{
	Id:          "id",
	BookId:      "book_id",
	Pv:          "pv",
	Date:        "date",
	Hour:        "hour",
	Source:      "source",
	AnalysisUrl: "analysis_url",
	CreatedAt:   "created_at",
	UpdatedAt:   "updated_at",
	DeletedAt:   "deleted_at",
}

// NewBookLogDao creates and returns a new DAO object for table data access.
func NewBookLogDao() *BookLogDao {
	return &BookLogDao{
		group:   "default",
		table:   "book_log",
		columns: bookLogColumns,
	}
}

// DB retrieves and returns the underlying raw database management object of current DAO.
func (dao *BookLogDao) DB() gdb.DB {
	return g.DB(dao.group)
}

// Table returns the table name of current dao.
func (dao *BookLogDao) Table() string {
	return dao.table
}

// Columns returns all column names of current dao.
func (dao *BookLogDao) Columns() BookLogColumns {
	return dao.columns
}

// Group returns the configuration group name of database of current dao.
func (dao *BookLogDao) Group() string {
	return dao.group
}

// Ctx creates and returns the Model for current DAO, It automatically sets the context for current operation.
func (dao *BookLogDao) Ctx(ctx context.Context) *gdb.Model {
	return dao.DB().Model(dao.table).Safe().Ctx(ctx)
}

// Transaction wraps the transaction logic using function f.
// It rollbacks the transaction and returns the error from function f if it returns non-nil error.
// It commits the transaction and returns nil if function f returns nil.
//
// Note that, you should not Commit or Rollback the transaction in function f
// as it is automatically handled by this function.
func (dao *BookLogDao) Transaction(ctx context.Context, f func(ctx context.Context, tx gdb.TX) error) (err error) {
	return dao.Ctx(ctx).Transaction(ctx, f)
}
