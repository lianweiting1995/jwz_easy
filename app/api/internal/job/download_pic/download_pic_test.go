package download_pic_test

import (
	"encoding/json"
	"github.com/gogf/gf/v2/frame/g"
	"github.com/hibiken/asynq"
	"golang.org/x/net/context"
	"jwz_easy/app/api/internal/job/download_pic"
	_ "jwz_easy/app/api/internal/logic/source"
	"testing"
)

func TestDownloadPicJob_Handle(t *testing.T) {
	appPathVal, _ := g.Cfg().Get(context.TODO(), "server.serverRoot")
	var basePath string
	err := appPathVal.Scan(&basePath)
	if err != nil {
		panic(err)
	}
	job := download_pic.NewIDownloadPicJob()
	payload := download_pic.DownloadPicPayload{
		SourcePic: "https://www.x599xs.com/images/41/41764/41764s.jpg",
		SavePic:   basePath + "/images/41/41764/41764s.jpg",
	}
	data, _ := json.Marshal(payload)
	task := asynq.NewTask(download_pic.DownloadPicJobName, data)
	err = job.Handle(context.TODO(), task)
	if err != nil {
		panic(err)
	}
}
