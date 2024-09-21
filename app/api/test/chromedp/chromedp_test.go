package chromedp_test

import (
	"fmt"
	"golang.org/x/net/context"
	"log"
	"testing"
	"time"

	"github.com/chromedp/chromedp"
)

func TestChromeDp(t *testing.T) {
	// 创建一个新的上下文
	ctx, cancel := chromedp.NewContext(context.Background())
	defer cancel()

	// 设置超时
	ctx, cancel = context.WithTimeout(ctx, 30*time.Second)
	defer cancel()

	var res string

	// 执行任务
	err := chromedp.Run(ctx,
		// 导航到目标网页
		chromedp.Navigate("https://www.xs8.cn/book/28888121904347104"),
		// 等待页面的某个元素加载（确保 JavaScript 执行完成）
		chromedp.WaitVisible("body", chromedp.ByQuery), // 等待 body 加载完成
		// 等待 JavaScript 完成渲染
		chromedp.Sleep(10*time.Second), // 等待额外的时间，确保 JS 执行
		// 执行 JavaScript
		chromedp.Evaluate(`document.documentElement.outerHTML`, &res),
	)
	if err != nil {
		log.Fatal(err)
	}

	// 输出结果
	fmt.Println("内容:", res)
}
