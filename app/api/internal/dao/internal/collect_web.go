// ==========================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// ==========================================================================

package internal

import (
	"context"

	"github.com/gogf/gf/v2/database/gdb"
	"github.com/gogf/gf/v2/frame/g"
)

// CollectWebDao is the data access object for table collect_web.
type CollectWebDao struct {
	table   string            // table is the underlying table name of the DAO.
	group   string            // group is the database configuration group name of current DAO.
	columns CollectWebColumns // columns contains all the column names of Table for convenient usage.
}

// CollectWebColumns defines and stores column names for table collect_web.
type CollectWebColumns struct {
	Id          string //
	Name        string // 站址名称
	Domain      string // 域名
	Rule        string // 采集规则
	CustomRules string // 自定义规则
	Status      string // 站点状态：1=正常使用,2=已停用,
	IsUseProxy  string // 是否使用代理：1=使用,2=不使用
	Scheme      string // 协议
	Weight      string // 权重
	MaxNumber   string // 最大的ID数
	IsShowList  string // 当前的站点数据是否展示在列表里：1=展示,2=不展示
	DemoUrl     string // 测试链接
	CollectType string // 采集类型：1=单页采集，2=拆分采集
	CreatedAt   string //
	UpdatedAt   string //
	DeletedAt   string //
}

// collectWebColumns holds the columns for table collect_web.
var collectWebColumns = CollectWebColumns{
	Id:          "id",
	Name:        "name",
	Domain:      "domain",
	Rule:        "rule",
	CustomRules: "custom_rules",
	Status:      "status",
	IsUseProxy:  "is_use_proxy",
	Scheme:      "scheme",
	Weight:      "weight",
	MaxNumber:   "max_number",
	IsShowList:  "is_show_list",
	DemoUrl:     "demo_url",
	CollectType: "collect_type",
	CreatedAt:   "created_at",
	UpdatedAt:   "updated_at",
	DeletedAt:   "deleted_at",
}

// NewCollectWebDao creates and returns a new DAO object for table data access.
func NewCollectWebDao() *CollectWebDao {
	return &CollectWebDao{
		group:   "default",
		table:   "collect_web",
		columns: collectWebColumns,
	}
}

// DB retrieves and returns the underlying raw database management object of current DAO.
func (dao *CollectWebDao) DB() gdb.DB {
	return g.DB(dao.group)
}

// Table returns the table name of current dao.
func (dao *CollectWebDao) Table() string {
	return dao.table
}

// Columns returns all column names of current dao.
func (dao *CollectWebDao) Columns() CollectWebColumns {
	return dao.columns
}

// Group returns the configuration group name of database of current dao.
func (dao *CollectWebDao) Group() string {
	return dao.group
}

// Ctx creates and returns the Model for current DAO, It automatically sets the context for current operation.
func (dao *CollectWebDao) Ctx(ctx context.Context) *gdb.Model {
	return dao.DB().Model(dao.table).Safe().Ctx(ctx)
}

// Transaction wraps the transaction logic using function f.
// It rollbacks the transaction and returns the error from function f if it returns non-nil error.
// It commits the transaction and returns nil if function f returns nil.
//
// Note that, you should not Commit or Rollback the transaction in function f
// as it is automatically handled by this function.
func (dao *CollectWebDao) Transaction(ctx context.Context, f func(ctx context.Context, tx gdb.TX) error) (err error) {
	return dao.Ctx(ctx).Transaction(ctx, f)
}
