package resource

import (
	"embed"
	_ "embed"
)

// 添加子仓库的数据 http://8.134.192.76:3000/lian/jwz_easy_front.git

//go:embed front/build/*
var Front embed.FS
