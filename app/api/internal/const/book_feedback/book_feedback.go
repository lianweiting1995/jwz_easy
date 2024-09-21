package book_feedback

const (
	StatusWait   = iota + 1 // 待处理
	StatusHandle            // 已处理
	StatusPass              // 暂不处理
)
