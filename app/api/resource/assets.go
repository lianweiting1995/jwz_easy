package resource

import (
	"embed"
	_ "embed"
)

// 添加用户侧子仓库数据 http://8.134.192.76:3000/lian/jwz_easy_front.git
// 添加管理后台子仓库数据 http://8.134.192.76:3000/lian/jwz_easy_admin.git

//go:embed front/build/*
var Front embed.FS

// --- go:embed admin/build/*
var Admin embed.FS

// IP查询数据库

//go:embed GeoLite2-City.mmdb
var GeoLite embed.FS

//go:embed template
var Templates embed.FS
