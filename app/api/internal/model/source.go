package model

type DownloadInput struct {
	SourcePath string
	SavePath   string
	FileName   string
	IsProxy    bool
}

type DownloadOutput struct {
	SavePath     string
	SaveFileName string
}
