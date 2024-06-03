// ==========================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// ==========================================================================

package internal

import (
	"context"

	"github.com/gogf/gf/v2/database/gdb"
	"github.com/gogf/gf/v2/frame/g"
)

// AdDao is the data access object for table ad.
type AdDao struct {
	table   string    // table is the underlying table name of the DAO.
	group   string    // group is the database configuration group name of current DAO.
	columns AdColumns // columns contains all the column names of Table for convenient usage.
}

// AdColumns defines and stores column names for table ad.
type AdColumns struct {
	Id        string //
	Title     string //
	Desc      string // 详情
	Link      string //
	Cover     string //
	Type      string // 类型：1=首页滚动,2=详情,3=内容,4=弹窗
	Rule      string // 广告规则
	Tags      string // 广告标签
	ExpireAt  string // 有效时长
	CreatedAt string //
	UpdatedAt string //
	DeletedAt string //
	Target    string // 跳转方式：1=内部跳转,2=外部跳转,3=拉起小窗口
}

// adColumns holds the columns for table ad.
var adColumns = AdColumns{
	Id:        "id",
	Title:     "title",
	Desc:      "desc",
	Link:      "link",
	Cover:     "cover",
	Type:      "type",
	Rule:      "rule",
	Tags:      "tags",
	ExpireAt:  "expire_at",
	CreatedAt: "created_at",
	UpdatedAt: "updated_at",
	DeletedAt: "deleted_at",
	Target:    "target",
}

// NewAdDao creates and returns a new DAO object for table data access.
func NewAdDao() *AdDao {
	return &AdDao{
		group:   "default",
		table:   "ad",
		columns: adColumns,
	}
}

// DB retrieves and returns the underlying raw database management object of current DAO.
func (dao *AdDao) DB() gdb.DB {
	return g.DB(dao.group)
}

// Table returns the table name of current dao.
func (dao *AdDao) Table() string {
	return dao.table
}

// Columns returns all column names of current dao.
func (dao *AdDao) Columns() AdColumns {
	return dao.columns
}

// Group returns the configuration group name of database of current dao.
func (dao *AdDao) Group() string {
	return dao.group
}

// Ctx creates and returns the Model for current DAO, It automatically sets the context for current operation.
func (dao *AdDao) Ctx(ctx context.Context) *gdb.Model {
	return dao.DB().Model(dao.table).Safe().Ctx(ctx)
}

// Transaction wraps the transaction logic using function f.
// It rollbacks the transaction and returns the error from function f if it returns non-nil error.
// It commits the transaction and returns nil if function f returns nil.
//
// Note that, you should not Commit or Rollback the transaction in function f
// as it is automatically handled by this function.
func (dao *AdDao) Transaction(ctx context.Context, f func(ctx context.Context, tx gdb.TX) error) (err error) {
	return dao.Ctx(ctx).Transaction(ctx, f)
}
