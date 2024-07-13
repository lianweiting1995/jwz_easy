package download_pic_test

import (
	"encoding/json"
	"jwz_easy/app/api/internal/job/download_pic"
	_ "jwz_easy/app/api/internal/logic/source"
	"testing"

	_ "github.com/gogf/gf/contrib/drivers/mysql/v2"
	"github.com/gogf/gf/v2/frame/g"
	"github.com/hibiken/asynq"
	"golang.org/x/net/context"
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
		SourcePic: "https://www.43kanshu.com/images/94137/94137956/94137956s.jpg",
		SavePath:  "/home/lian/Download/pic",
		Type:      0,
		BookId:    957,
	}
	data, _ := json.Marshal(payload)
	task := asynq.NewTask(download_pic.DownloadPicJobName, data)
	err = job.Handle(context.TODO(), task)
	if err != nil {
		panic(err)
	}
}
