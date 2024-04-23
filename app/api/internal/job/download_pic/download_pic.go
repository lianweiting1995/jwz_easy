package download_pic

import (
	"context"
	"encoding/json"
	"github.com/hibiken/asynq"
	"jwz_easy/app/api/internal/job"
	"jwz_easy/app/api/internal/model"
	"jwz_easy/app/api/internal/service"
)

var DownloadPicJobName = "job:download_pic"

type DownloadPicJob struct {
}

func (d DownloadPicJob) Handle(ctx context.Context, task *asynq.Task) error {
	var payload DownloadPicPayload
	err := json.Unmarshal(task.Payload(), &payload)
	if err != nil {
		return err
	}
	return service.Source().Download(ctx, model.DownloadInput{
		SourcePath: payload.SourcePic,
		SavePath:   payload.SavePic,
		IsProxy:    false,
	})
}

type DownloadPicPayload struct {
	SourcePic string
	SavePic   string
}

func NewIDownloadPicJob() job.Job {
	return DownloadPicJob{}
}
