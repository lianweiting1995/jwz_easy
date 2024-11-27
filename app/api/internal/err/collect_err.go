package err

import "errors"

var CollectNotExistsErr = errors.New("book is not exists")
var CollectContentParseEmpty = errors.New("url content parse empty")
