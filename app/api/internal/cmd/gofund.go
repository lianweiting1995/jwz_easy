package cmd

import (
	"fmt"
	"github.com/gogf/gf/v2/os/gcmd"
	"golang.org/x/net/context"
	"jwz_easy/app/api/internal/global"
	"jwz_easy/app/api/internal/model"
	"jwz_easy/app/api/internal/service"
	"sync"
)

var (
	GoFundInitCmd = gcmd.Command{
		Name:  "goFund",
		Usage: "goFund",
		Brief: "control goFund",
		Func: func(ctx context.Context, parser *gcmd.Parser) (err error) {
			con := parser.GetOpt("con").String()
			err = initGoFund(ctx)
			if err != nil {
				return
			}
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
						PageSize: 100,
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
							var tags []string
							for _, tag := range val.Tags {
								tags = append(tags, tag.Name)
							}
							err := service.Collect().PushGoFund(ctx, model.PushGofundInput{
								BookId:   uint32(val.Id),
								BookName: val.Title,
								Author: struct {
									Id   uint
									Name string
								}{Id: val.AuthorId, Name: val.Author},
								Description: val.Description,
								Cover:       val.Cover,
								Tags:        tags,
							})
							if err != nil {
								panic(err)
							}
						}
					}(*result, page)
				}
				wg.Wait()

				fmt.Println("start init success!!")
			default:
				fmt.Println("invalid option!! eg: go run main.go -con=clean")
			}

			return nil
		},
	}
)
