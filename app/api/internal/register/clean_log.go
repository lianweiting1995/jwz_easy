package register

import (
	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/os/gcron"
	"golang.org/x/net/context"
	"io/fs"
	"jwz_easy/app/api/internal/helper"
	"os"
	"path/filepath"
	"slices"
	"strings"
)

// 开启日志清理

var logs = []string{
	"collect_url",
	"cron",
	"job",
	"analysis_book",
	"download_book",
}

func InitCleanLog(ctx context.Context) {
	_, err := gcron.AddSingleton(ctx, "# */30 * * * *", func(ctx context.Context) {
		dates := helper.GetLastDay(g.Cfg().MustGet(ctx, "logger.expire_at").Int())

		clearLogFn := func(path string) {
			if path == "" {
				return
			}
			err := filepath.Walk(path, func(path string, info fs.FileInfo, err error) error {
				if err != nil {
					return err
				}
				if !info.IsDir() {
					pathArr := strings.Split(info.Name(), ".")
					if !slices.Contains(dates, pathArr[0]) {
						err = os.Remove(path)
						return err
					}
				}

				return nil
			})
			if err != nil {
				g.Log().Errorf(ctx, "clean log file failed ! err: %+v", err)
			}
		}

		// 读取日志下的文件
		rootPath := g.Log().GetPath()
		clearLogFn(rootPath)

		for _, log := range logs {
			clearLogFn(g.Log(log).GetPath())
		}
	})

	if err != nil {
		g.Log().Errorf(ctx, "Failed to start the log cleaning task. err: %+v", err)
		return
	}
	g.Log().Infof(ctx, "Success to start the log cleaning task.")
}
