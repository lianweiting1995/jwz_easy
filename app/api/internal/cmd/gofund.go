package cmd

import (
	"fmt"
	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/os/gcmd"
	global2 "github.com/sea-team/gofound/global"
	"golang.org/x/net/context"
	"jwz_easy/app/api/internal/global"
	"jwz_easy/app/api/internal/model"
	"jwz_easy/app/api/internal/register"
	"jwz_easy/app/api/internal/service"
	"sync"
	"time"
)

var (
	GoFundInitCmd = gcmd.Command{
		Name:  "goFund",
		Usage: "goFund",
		Brief: "control goFund",
		Func: func(ctx context.Context, parser *gcmd.Parser) (err error) {
			con := parser.GetOpt("con").String()
			cfg, err := g.Cfg().Get(ctx, "gofund")
			if err != nil {
				return
			}

			var goFundCfg global2.Config
			if err == nil {
				err = cfg.Scan(&goFundCfg)
			}
			// 关闭后台
			goFundCfg.EnableAdmin = false
			register.GofundInit(ctx, goFundCfg)

			switch con {
			case "clean":
				fmt.Println("start clean goFund……")
				err = global.ComposerGoFund.DBClean(ctx)
				if err != nil {
					return
				}
				fmt.Println("start clean success!!")
			case "init":
				fmt.Println("start init goFund....")
				var page int
				var wg sync.WaitGroup
				for {
					page += 1
					result, err := service.Book().List(ctx, model.BookListInput{
						Page:     page,
						PageSize: 1000,
					})
					if err != nil {
						panic(err)
					}
					if result.Books == nil || len(result.Books) == 0 {
						break
					}
					wg.Add(1)
					go func(list model.BookListOutput, page int) {
						defer wg.Done()
						fmt.Printf("init handle page is %d \n", page)
						for _, val := range list.Books {
							err := service.Collect().PushGoFund(ctx, model.PushGofundInput{
								BookId:   uint32(val.Id),
								BookName: val.Title,
								Author: struct {
									Id   uint
									Name string
								}{Id: val.AuthorId, Name: val.Author},
								Description: val.Description,
								Cover:       val.Cover,
								Tags:        val.Tags,
								Cates:       val.Cates,
							})
							if err != nil {
								panic(err)
							}
						}
					}(*result, page)
				}
				wg.Wait()
				fmt.Println("wait insert data")
				time.Sleep(10 * time.Second)
				fmt.Println("start init success!!")
			default:
				fmt.Println("invalid option!! eg: go run main.go -con=clean")
			}

			return nil
		},
	}
)
