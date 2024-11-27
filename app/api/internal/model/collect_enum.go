package model

type CollectType int

const CollectAll CollectType = 1        // 统一采集，章节和简介是同一个链接
const CollectSeparation CollectType = 2 // 独立采集，章节和简介是两个链接
