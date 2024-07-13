package download_pic

import (
	"context"
	"encoding/json"
	"fmt"
	"jwz_easy/app/api/internal/dao"
	"jwz_easy/app/api/internal/job"
	"jwz_easy/app/api/internal/model"
	"jwz_easy/app/api/internal/model/do"
	"jwz_easy/app/api/internal/service"

	"github.com/hibiken/asynq"
)

var DownloadPicJobName = "job:download_pic"

type DownType int

const (
	BookCover DownType = iota // 书籍封面采集
)

type DownloadPicJob struct {
}

func (d DownloadPicJob) Handle(ctx context.Context, task *asynq.Task) error {
	var payload DownloadPicPayload
	err := json.Unmarshal(task.Payload(), &payload)
	if err != nil {
		return err
	}

	output, err := service.Source().Download(ctx, model.DownloadInput{
		SourcePath: payload.SourcePic,
		SavePath:   payload.SavePath,
		IsProxy:    false,
	})
	if err != nil {
		return err
	}

	switch payload.Type {
	case BookCover:
		// 更新图片
		_, err = dao.Book.Ctx(ctx).Where("id = ?", payload.BookId).Update(do.Book{
			CoverPath: fmt.Sprintf("%s/%s", output.SavePath, output.SaveFileName),
		})
	}

	return err
}

type DownloadPicPayload struct {
	SourcePic string   `json:"source_pic"`
	SavePath  string   `json:"save_path"`
	Type      DownType `json:"type"`
	BookId    uint     `json:"book_id"`
}

func NewIDownloadPicJob() job.Job {
	return DownloadPicJob{}
}
