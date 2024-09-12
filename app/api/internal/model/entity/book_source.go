// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package entity

import (
	"github.com/gogf/gf/v2/os/gtime"
)

// BookSource is the golang structure for table book_source.
type BookSource struct {
	Id               uint        `json:"id"                 ` //
	BookId           uint        `json:"book_id"            ` // book.id
	CollectWebId     uint        `json:"collect_web_id"     ` // book_collect_web.id
	Url              string      `json:"url"                ` // 跳转链接
	ChapterNumber    int         `json:"chapter_number"     ` // 章节数
	LastChapterName  string      `json:"last_chapter_name"  ` // 最后的章节名称
	LastUpdateAt     *gtime.Time `json:"last_update_at"     ` // 最后的更新时间
	LastCollectAt    *gtime.Time `json:"last_collect_at"    ` // 最后的采集时间
	Chapters         string      `json:"chapters"           ` // 章节列表
	Content          []byte      `json:"content"            ` // 文本内容
	ChapterLastIndex int         `json:"chapter_last_index" ` // 采集章节的最后索引
	Weight           int         `json:"weight"             ` // 权重，越大则优先选中
	CreatedAt        *gtime.Time `json:"created_at"         ` //
	UpdatedAt        *gtime.Time `json:"updated_at"         ` //
	DeletedAt        *gtime.Time `json:"deleted_at"         ` //
	LastIndex        uint        `json:"last_index"         ` // 最后的章节位置
}
