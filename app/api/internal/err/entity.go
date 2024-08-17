package err

import (
	"github.com/gogf/gf/v2/errors/gcode"
)

var (
	CodeTokenTimeout = NewICode(1000, "token is time out")
)

type Code struct {
	code   int
	msg    string
	detail string
}

func (c *Code) Code() int {
	return c.code
}

func (c *Code) Message() string {
	return c.msg
}

func (c *Code) Detail() interface{} {
	return c.detail
}

func (c *Code) SetDetail(detail string) {
	c.detail = detail
}

func NewICode(code int, msg string) gcode.Code {
	return &Code{
		code: code,
		msg:  msg,
	}
}

var ErrCodes = map[error]gcode.Code{
	BookChapterNotExists: NewICode(10000, BookChapterNotExists.Error()),
}
