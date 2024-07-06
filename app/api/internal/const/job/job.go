package job

const (
	JobTypeCollectWebBook = iota + 1
	JobTypeCollectSource
	JobTypeCollectCover
	JobTypeBookUpdate
)

const (
	JobStateFalse = iota
	JobStateTrue
)
