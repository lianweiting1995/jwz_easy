package err

import (
	"errors"
)

var JwtBlackErr = errors.New("token is in black list")
