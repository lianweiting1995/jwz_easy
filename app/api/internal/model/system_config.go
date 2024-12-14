package model

import "time"

// 管理员账号
type AdminConfig struct {
	Username string `json:"username"` // 用户名称
	Password string `json:"passwd"`   // 密码
}

// 上传文件配置
type FileConfig struct {
	Path   string `json:"path"`   // 上传文件存放路径
	Domain string `json:"domain"` // 上传文件的访问域名
}

// 定时任务
type CronConfig struct {
	Switch bool `json:"switch"` // 开关
}

// 书籍配置
type BookConfig struct {
	CoverPath    string // 封面路径
	ChapterPath  string // 章节下载存放路径
	CoverDomain  string // 封面访问域名
	DownloadPath string `json:"download_path"` // 封面下载存放路径
}

// 队列任务配置
type AsynqCfg struct {
	Address     string           `json:"address"`
	Db          int              `json:"db"`
	Pass        string           `json:"pass"`
	Username    string           `json:"username"`
	MaxRetry    int              `json:"max_retry"`
	RetryTime   time.Duration    `json:"retry_time"`
	Timeout     time.Duration    `json:"timeout"`
	Jobs        []AsynqJobConfig `json:"jobs"`
	Concurrency int              `json:"concurrency"`
}

// 单个任务配置
type AsynqJobConfig struct {
	Name        string        `json:"name"`
	MaxRetry    int           `json:"max_retry"`
	RetryTime   time.Duration `json:"retry_time"`
	Queue       int           `json:"queue"`
	Concurrency int           `json:"concurrency"`
	Timeout     time.Duration `json:"timeout"`
}

type TGRobotConfig struct {
	Proxy      string  `json:"proxy"`        // 代理路径
	Token      string  `json:"token"`        // 访问token
	IsProxy    bool    `json:"is_proxy"`     // 是否启用代理
	LogGroupId float64 `json:"log_group_id"` // 发送的群组ID
}

// 代理配置
type ProxyConfig struct {
	Url string `json:"url"` // 代理路径
}

// 发送邮箱配置
type EmailConfig struct {
	SSL  bool   `json:"ssl"`  // 是否启用ssl
	From string `json:"from"` // 发件人邮箱地址
	Host string `json:"host"` // 域名
	Pass string `json:"pass"` // 密码
	Port uint   `json:"port"` // 端口
}

type SystemConfigDetailOutput struct {
	Admin      DetailItem[AdminConfig]
	File       DetailItem[FileConfig]
	Cron       DetailItem[CronConfig]
	Book       DetailItem[BookConfig]
	CorsDoamin DetailItem[[]string]
	AsynqCfg   DetailItem[AsynqCfg]
	TgRobot    DetailItem[TGRobotConfig]
	Proxy      DetailItem[ProxyConfig]
	Email      DetailItem[EmailConfig]
}

type DetailItem[T AdminConfig | FileConfig | CronConfig | BookConfig | []string | AsynqCfg | TGRobotConfig | ProxyConfig | EmailConfig] struct {
	Params T      `json:"params"`
	Desc   string `json:"desc"`
}
