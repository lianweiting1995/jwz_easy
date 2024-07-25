// ==========================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// ==========================================================================

package internal

import (
	"context"

	"github.com/gogf/gf/v2/database/gdb"
	"github.com/gogf/gf/v2/frame/g"
)

// RequestLogDao is the data access object for table request_log.
type RequestLogDao struct {
	table   string            // table is the underlying table name of the DAO.
	group   string            // group is the database configuration group name of current DAO.
	columns RequestLogColumns // columns contains all the column names of Table for convenient usage.
}

// RequestLogColumns defines and stores column names for table request_log.
type RequestLogColumns struct {
	Id     string //
	Ip     string // IP
	Uid    string // 用户ID
	Host   string // 来源域名
	Year   string // 年
	Month  string // 月
	Day    string // 日
	Number string // 请求次数
}

// requestLogColumns holds the columns for table request_log.
var requestLogColumns = RequestLogColumns{
	Id:     "id",
	Ip:     "ip",
	Uid:    "uid",
	Host:   "host",
	Year:   "year",
	Month:  "month",
	Day:    "day",
	Number: "number",
}

// NewRequestLogDao creates and returns a new DAO object for table data access.
func NewRequestLogDao() *RequestLogDao {
	return &RequestLogDao{
		group:   "default",
		table:   "request_log",
		columns: requestLogColumns,
	}
}

// DB retrieves and returns the underlying raw database management object of current DAO.
func (dao *RequestLogDao) DB() gdb.DB {
	return g.DB(dao.group)
}

// Table returns the table name of current dao.
func (dao *RequestLogDao) Table() string {
	return dao.table
}

// Columns returns all column names of current dao.
func (dao *RequestLogDao) Columns() RequestLogColumns {
	return dao.columns
}

// Group returns the configuration group name of database of current dao.
func (dao *RequestLogDao) Group() string {
	return dao.group
}

// Ctx creates and returns the Model for current DAO, It automatically sets the context for current operation.
func (dao *RequestLogDao) Ctx(ctx context.Context) *gdb.Model {
	return dao.DB().Model(dao.table).Safe().Ctx(ctx)
}

// Transaction wraps the transaction logic using function f.
// It rollbacks the transaction and returns the error from function f if it returns non-nil error.
// It commits the transaction and returns nil if function f returns nil.
//
// Note that, you should not Commit or Rollback the transaction in function f
// as it is automatically handled by this function.
func (dao *RequestLogDao) Transaction(ctx context.Context, f func(ctx context.Context, tx gdb.TX) error) (err error) {
	return dao.Ctx(ctx).Transaction(ctx, f)
}
