package job

const (
	JobTypeCollectWebBook = iota + 1
	JobTypeCollectSource
	JobTypeCollectCover
	JobTypeBookUpdate
	JobTypeBookCoverDownload
)

const (
	JobStateFalse = iota
	JobStateTrue
)
