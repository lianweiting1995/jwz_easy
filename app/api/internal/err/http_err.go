package err

import "errors"

// ProxyErr 代理异常
var ProxyErr = errors.New("proxy exceptions")
var HttpRequestFailed = errors.New("request is failed")
