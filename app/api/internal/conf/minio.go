package conf

type Minio struct {
	Endpoint        string `json:"endpoint"`
	AccessKeyId     string `json:"access_key_id"`
	SecretAccessKey string `json:"secret_access_key"`
	UseSsl          bool   `json:"use_ssl"`
	Bucket          string `json:"bucket"`
	Location        string `json:"location"`
}
