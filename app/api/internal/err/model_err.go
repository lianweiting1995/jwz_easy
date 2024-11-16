package err

import "errors"

var (
	// RecordNotExistsErr 记录不存在
	RecordNotExistsErr = errors.New("record does not exists")
)
