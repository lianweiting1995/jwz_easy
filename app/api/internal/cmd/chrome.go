package cmd

import (
	"fmt"
	"github.com/chromedp/chromedp"
	"github.com/gogf/gf/v2/os/gcmd"
	"golang.org/x/net/context"
	"time"
)

var (
	Chrome = gcmd.Command{
		Name:  "chromeReq",
		Usage: "chromeReq",
		Brief: "use chrome request url",
		Func: func(ctx context.Context, parser *gcmd.Parser) (err error) {
			url := parser.GetOpt("url").String()

			// 创建一个新的上下文
			ctx, cancel := chromedp.NewContext(context.Background())
			defer cancel()

			// 设置超时
			ctx, cancel = context.WithTimeout(ctx, 30*time.Second)
			defer cancel()

			var res string

			// 倒计时
			go func() {
				ticker := time.NewTicker(100 * time.Millisecond) // 每0.1秒触发一次
				defer ticker.Stop()
				count := 10
				total := 100
				done := make(chan bool, 1)
				go func() {
					time.Sleep(10 * time.Second)
					done <- true
				}()

				for {
					select {
					case <-ticker.C:
						if count <= total {
							// 计算进度条的长度
							progress := count * 50 / total
							fmt.Printf("\r[")
							for i := 0; i < 50; i++ {
								if i < progress {
									fmt.Print("=")
								} else {
									fmt.Print(" ")
								}
							}
							fmt.Printf("] %d%%", count)
							count++
						}
					case <-done:
						return
					}
				}
			}()

			// 执行任务
			err = chromedp.Run(ctx,
				// 导航到目标网页
				chromedp.Navigate(url),
				// 等待页面的某个元素加载（确保 JavaScript 执行完成）
				chromedp.WaitVisible("body", chromedp.ByQuery), // 等待 body 加载完成
				// 等待 JavaScript 完成渲染
				chromedp.Sleep(10*time.Second), // 等待额外的时间，确保 JS 执行
				// 执行 JavaScript
				//chromedp.Evaluate(`document.title`, &res),
				chromedp.Evaluate(`document.documentElement.outerHTML`, &res),
			)
			if err != nil {
				return err
			}

			// 输出结果
			fmt.Println("内容:", res)

			return nil
		},
	}
)
