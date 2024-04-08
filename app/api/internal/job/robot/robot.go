package robot

import (
	"context"
	"encoding/json"
	"github.com/gogf/gf/v2/frame/g"
	"github.com/hibiken/asynq"
	"jwz_easy/app/api/internal/composer/queue"
	"jwz_easy/app/api/internal/composer/robot"
	"jwz_easy/app/api/internal/job"
	"time"
)

type tgCfg struct {
	IsProxy    bool   `json:"is_proxy"`
	Proxy      string `json:"proxy"`
	Token      string `json:"token"`
	LogGroupId string `json:"log_group_id"`
}

var RobotJobName = "job:robot"

type RobotJob struct {
}

// notifyNum 单位时间内的最大报警数
var notifyNum = 0
var maxNotifyNum = 10
var lastTime = time.Now()
var interval = 60 * time.Second

func (r RobotJob) Handle(ctx context.Context, t *asynq.Task) error {
	var err error
	payload := RobotPayload{}
	err = json.Unmarshal(t.Payload(), &payload)
	if err != nil {
		return err
	}
	// 自动平衡发送，限制单位时间内的发送数量
	if time.Now().Sub(lastTime) < interval && notifyNum > maxNotifyNum {
		q := queue.NewQueue()
		err = q.SendDelayJob(ctx, RobotJobName, t.Payload(), interval)
	} else {
		if notifyNum > maxNotifyNum {
			notifyNum = 0
		}
		lastTime = time.Now()
		notifyNum += 1
		err = notify(ctx, payload.Msg)
	}

	return err
}

func notify(ctx context.Context, msg robot.Msg) error {
	var cfg tgCfg
	config, err := g.Cfg().Get(ctx, "tg_robot")
	if err != nil {
		return err
	}
	err = config.Scan(&cfg)
	if err != nil {
		return err
	}

	bot := robot.NewIRobot(robot.Telegram{
		Proxy:      cfg.IsProxy,
		ProxyUrl:   cfg.Proxy,
		RobotToken: cfg.Token,
	})
	return bot.Send(ctx, msg, robot.AcceptObj{
		GroupId: cfg.LogGroupId,
		Type:    robot.AcceptTypeGroup,
	})
}

type RobotPayload struct {
	Msg robot.Msg
}

func NewIRobotJob() job.Job {
	return RobotJob{}
}
