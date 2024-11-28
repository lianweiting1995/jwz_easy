package go_rod_test

import (
	"fmt"
	"github.com/go-rod/rod"
	"github.com/go-rod/rod/lib/launcher"
	"testing"
)

func TestIndex(t *testing.T) {
	// 设置代理地址，例如 HTTP 代理
	proxyURL := "http://192.168.0.1:7899" // 替换为你的代理地址

	// 配置浏览器启动选项
	browser := rod.New().ControlURL(
		launcher.New().
			Proxy(proxyURL). // 设置代理
			NoSandbox(true).
			MustLaunch(),
	).MustConnect()

	// 打开页面测试代理
	page := browser.MustPage("https://www.piaotia.com/bookinfo/0/18.html") // 查看是否通过代理
	html, _ := page.MustElement("table").HTML()
	fmt.Println(html)

	// 关闭浏览器
	browser.MustClose()
}
