package cmd

import (
	"fmt"
	"github.com/go-rod/rod"
	"github.com/go-rod/rod/lib/launcher"
	"github.com/gogf/gf/v2/os/gcmd"
	"golang.org/x/net/context"
)

var (
	Chrome = gcmd.Command{
		Name:  "chromeReq",
		Usage: "chromeReq",
		Brief: "use chrome request url",
		Func: func(ctx context.Context, parser *gcmd.Parser) (err error) {
			url := parser.GetOpt("url").String()

			// 配置浏览器启动选项
			browser := rod.New().ControlURL(
				launcher.New().NoSandbox(true).
					Headless(true).
					Delete("user-data-dir").                         // 禁用用户数据目录
					Set("disk-cache-dir", "/dev/null").MustLaunch(), // 禁用磁盘缓存
			).MustConnect()

			// 打开页面测试代理
			page := browser.MustPage(url).MustWaitLoad() // 查看是否通过代理
			fmt.Println(page.MustHTML())

			// 关闭浏览器
			browser.MustClose()

			return nil
		},
	}
)
