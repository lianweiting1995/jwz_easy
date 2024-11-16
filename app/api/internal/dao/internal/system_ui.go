// ==========================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// ==========================================================================

package internal

import (
	"context"

	"github.com/gogf/gf/v2/database/gdb"
	"github.com/gogf/gf/v2/frame/g"
)

// SystemUiDao is the data access object for table system_ui.
type SystemUiDao struct {
	table   string          // table is the underlying table name of the DAO.
	group   string          // group is the database configuration group name of current DAO.
	columns SystemUiColumns // columns contains all the column names of Table for convenient usage.
}

// SystemUiColumns defines and stores column names for table system_ui.
type SystemUiColumns struct {
	Id      string // ID
	Title   string // 标题
	Weight  string // 权重
	Type    string // 类型：1=首页icon;2=广告script链接;3=友链
	Disable string // 开关：1=启用,2=关闭
	Config  string // 配置项
}

// systemUiColumns holds the columns for table system_ui.
var systemUiColumns = SystemUiColumns{
	Id:      "id",
	Title:   "title",
	Weight:  "weight",
	Type:    "type",
	Disable: "disable",
	Config:  "config",
}

// NewSystemUiDao creates and returns a new DAO object for table data access.
func NewSystemUiDao() *SystemUiDao {
	return &SystemUiDao{
		group:   "default",
		table:   "system_ui",
		columns: systemUiColumns,
	}
}

// DB retrieves and returns the underlying raw database management object of current DAO.
func (dao *SystemUiDao) DB() gdb.DB {
	return g.DB(dao.group)
}

// Table returns the table name of current dao.
func (dao *SystemUiDao) Table() string {
	return dao.table
}

// Columns returns all column names of current dao.
func (dao *SystemUiDao) Columns() SystemUiColumns {
	return dao.columns
}

// Group returns the configuration group name of database of current dao.
func (dao *SystemUiDao) Group() string {
	return dao.group
}

// Ctx creates and returns the Model for current DAO, It automatically sets the context for current operation.
func (dao *SystemUiDao) Ctx(ctx context.Context) *gdb.Model {
	return dao.DB().Model(dao.table).Safe().Ctx(ctx)
}

// Transaction wraps the transaction logic using function f.
// It rollbacks the transaction and returns the error from function f if it returns non-nil error.
// It commits the transaction and returns nil if function f returns nil.
//
// Note that, you should not Commit or Rollback the transaction in function f
// as it is automatically handled by this function.
func (dao *SystemUiDao) Transaction(ctx context.Context, f func(ctx context.Context, tx gdb.TX) error) (err error) {
	return dao.Ctx(ctx).Transaction(ctx, f)
}
