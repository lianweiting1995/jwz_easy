package model

type CollectType int

const CollectAll CollectType = 1        // 统一采集，章节和简介是同一个链接
const CollectSeparation CollectType = 2 // 独立采集，章节和简介是两个链接

// CollectBookStatusType 采集的书籍状态
type CollectBookStatusType int

const CollectBookStatusFinish CollectBookStatusType = 1  // 完结
const CollectBookStatusLoading CollectBookStatusType = 2 // 连载中
const CollectBookStatusBreak CollectBookStatusType = 3   // 断更

type CollectChapterType int

const CollectChapterTypeContent CollectChapterType = 0 // 正文
const CollectChapterTypeTitle CollectChapterType = 1   // 标题
