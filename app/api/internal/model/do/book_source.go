// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package do

import (
	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/os/gtime"
)

// BookSource is the golang structure of table book_source for DAO operations like Where/Data.
type BookSource struct {
	g.Meta           `orm:"table:book_source, do:true"`
	Id               interface{} //
	BookId           interface{} // book.id
	CollectWebId     interface{} // book_collect_web.id
	Url              interface{} // 跳转链接
	DescUrl          interface{} // 详情链接
	ChapterNumber    interface{} // 章节数
	LastChapterName  interface{} // 最后的章节名称
	LastUpdateAt     *gtime.Time // 最后的更新时间
	LastCollectAt    *gtime.Time // 最后的采集时间
	Chapters         interface{} // 章节列表
	Content          []byte      // 文本内容
	ChapterLastIndex interface{} // 采集章节的最后索引
	Weight           interface{} // 权重，越大则优先选中
	CreatedAt        *gtime.Time //
	UpdatedAt        *gtime.Time //
	DeletedAt        *gtime.Time //
	LastIndex        interface{} // 最后的章节位置
}
