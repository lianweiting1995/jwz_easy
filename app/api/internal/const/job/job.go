package job

const (
	JobTypeCollectWebBook = iota + 1
	JobTypeCollectSource
	JobTypeCollectCover
	JobTypeBookUpdate
	JobTypeBookCoverDownload
	JobTypeUpdateRankList
	JobTypeDownloadBook
)

const (
	JobStateFalse = iota
	JobStateTrue
)
