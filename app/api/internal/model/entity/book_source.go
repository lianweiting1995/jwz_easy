// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package entity

import (
	"github.com/gogf/gf/v2/os/gtime"
)

// BookSource is the golang structure for table book_source.
type BookSource struct {
	Id               uint        `json:"id"                 orm:"id"                 ` //
	BookId           uint        `json:"book_id"            orm:"book_id"            ` // book.id
	CollectWebId     uint        `json:"collect_web_id"     orm:"collect_web_id"     ` // book_collect_web.id
	Url              string      `json:"url"                orm:"url"                ` // 跳转链接
	DescUrl          string      `json:"desc_url"           orm:"desc_url"           ` // 详情链接
	ChapterNumber    int         `json:"chapter_number"     orm:"chapter_number"     ` // 章节数
	LastChapterName  string      `json:"last_chapter_name"  orm:"last_chapter_name"  ` // 最后的章节名称
	LastUpdateAt     *gtime.Time `json:"last_update_at"     orm:"last_update_at"     ` // 最后的更新时间
	LastCollectAt    *gtime.Time `json:"last_collect_at"    orm:"last_collect_at"    ` // 最后的采集时间
	Chapters         string      `json:"chapters"           orm:"chapters"           ` // 章节列表
	Content          []byte      `json:"content"            orm:"content"            ` // 文本内容
	ChapterLastIndex int         `json:"chapter_last_index" orm:"chapter_last_index" ` // 采集章节的最后索引
	Weight           int         `json:"weight"             orm:"weight"             ` // 权重，越大则优先选中
	CreatedAt        *gtime.Time `json:"created_at"         orm:"created_at"         ` //
	UpdatedAt        *gtime.Time `json:"updated_at"         orm:"updated_at"         ` //
	DeletedAt        *gtime.Time `json:"deleted_at"         orm:"deleted_at"         ` //
	LastIndex        uint        `json:"last_index"         orm:"last_index"         ` // 最后的章节位置
}
