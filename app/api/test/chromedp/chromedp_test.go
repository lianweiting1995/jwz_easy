package chromedp_test

import (
	"errors"
	"fmt"
	"github.com/chromedp/cdproto/network"
	"golang.org/x/net/context"
	"log"
	"strings"
	"sync"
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

func TestGetA(t *testing.T) {
	// 设置代理地址
	proxyURL := "http://127.0.0.1:7890" // 替换为你的代理地址

	// 创建上下文并设置代理
	opts := append(chromedp.DefaultExecAllocatorOptions[:],
		chromedp.ProxyServer(proxyURL),
		chromedp.UserAgent("Mozilla/5.0 (Macintosh; Intel Mac OS X 10_15_7) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/129.0.0.0 Safari/537.36"),
	)
	allocCtx, cancel := chromedp.NewExecAllocator(context.Background(), opts...)
	defer cancel()

	wg := sync.WaitGroup{}

	for i := 1; i < 60; i++ {
		wg.Add(1)
		go func(i int) {
			defer func() {
				wg.Done()
			}()
			ctx, cancel := chromedp.NewContext(allocCtx)
			defer cancel()

			var res string
			index := 0
			err := chromedp.Run(ctx,
				network.Enable(),
				network.SetExtraHTTPHeaders(map[string]interface{}{
					//"Proxy-Authorization": "Basic your-auth", // 如果需要身份验证
				}),
				chromedp.ActionFunc(func(ctx context.Context) error {
					chromedp.ListenTarget(ctx, func(ev interface{}) {
						if ev, ok := ev.(*network.EventRequestWillBeSent); ok {
							if strings.Index(ev.Request.URL, "video.m3u8") != -1 ||
								strings.Index(ev.Request.URL, "cover-n.jpg") != -1 {
								fmt.Printf("%d:%s\n", i, ev.Request.URL)
								index++
								if index == 2 {
									cancel()
								}
							}
							//go func() {
							//	if err := chromedp.Run(ctx,
							//		page.HandleJavaScriptDialog(true),
							//	); err != nil {
							//		log.Fatal(err)
							//	}
							//}()
						}
					})
					return nil
				}),
				chromedp.Navigate(fmt.Sprintf("https://missav.com/dm13/ja/jyma-%03d", i)), // 替换为你的目标网址
				chromedp.WaitVisible("body", chromedp.ByQuery),
				// 等待 JavaScript 完成渲染
				chromedp.Sleep(10*time.Second), // 等待额外的时间，确保 JS 执行
				// 执行 JavaScript
				chromedp.Evaluate(`document.documentElement.outerHTML`, &res),
			)

			if err != nil && !errors.Is(err, context.Canceled) {
				fmt.Println("Error:", err)
			}
		}(i)
	}

	wg.Wait()
}
