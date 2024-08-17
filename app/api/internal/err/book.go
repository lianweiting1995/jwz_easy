package err

import (
	"errors"
)

// 章节未找到
var BookChapterNotExists = errors.New("chapter is not exists")
