package model

type DownloadInput struct {
	SourcePath string
	SavePath   string
	IsProxy    bool
}

type DownloadOutput struct {
	SavePath     string
	SaveFileName string
}
