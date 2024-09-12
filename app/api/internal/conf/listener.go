package conf

import "jwz_easy/app/api/internal/listener"

// Listeners 注册监听器
var Listeners = []listener.IListener{
	listener.NewDemo(),
	listener.NewIBookLogListener(),
	listener.NewIBookSourceListener(),
	listener.NewIGoFundCacheListener(),
	listener.NewIRequestCollectWebListener(),
}
