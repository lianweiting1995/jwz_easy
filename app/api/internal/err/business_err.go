package err

import (
	"errors"
)

var UserNotFoundErr = errors.New("用户不存在")

var BookIdInvalidErr = errors.New("invalid id")
