package book

const (
	FinishEnd         = iota + 1 // 已完结
	FinishLoading                // 连载中
	FinishBreakUpdate            // 断更
)

const (
	IsDownloadWait = iota + 1 // 等待下载
	IsDownloadTrue            // 已下载完成
)
