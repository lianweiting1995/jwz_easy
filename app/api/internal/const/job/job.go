package job

const (
	JobTypeCollectWebBook    = iota + 1 // 采集指定站点数据
	JobTypeCollectSource                // 采集源数据
	JobTypeCollectCover                 // 采集书籍图片
	JobTypeBookUpdate                   // 更新书籍信息
	JobTypeBookCoverDownload            // 下载图片
	JobTypeUpdateRankList               // 更新推荐列表
	JobTypeDownloadBook                 // 下载书籍内容
	JobTypeUpdateCategoryNum            // 更新分类书籍数
	JobTypeCacheTagBook                 // 缓存标签下的书籍
	JobTypeCacheCategoryTag             // 缓存分类下的标签
	JobTypeDemo              = 999      // 测试任务类型
)

const (
	JobStateFalse = iota
	JobStateTrue
)
