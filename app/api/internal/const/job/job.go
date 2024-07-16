package job

const (
	JobTypeCollectWebBook = iota + 1
	JobTypeCollectSource
	JobTypeCollectCover
	JobTypeBookUpdate
	JobTypeBookCoverDownload
	JobTypeUpdateRankList
)

const (
	JobStateFalse = iota
	JobStateTrue
)
