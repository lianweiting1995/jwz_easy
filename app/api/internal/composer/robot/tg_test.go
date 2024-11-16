package robot_test

import (
	"context"
	"github.com/gogf/gf/v2/frame/g"
	"jwz_easy/app/api/internal/composer/robot"
	"testing"
)

func TestTelegram_Send(t *testing.T) {
	config, err := g.Cfg().Get(context.TODO(), "tg_robot")
	if err != nil {
		panic(err)
	}
	type tgCfg struct {
		IsProxy    bool   `json:"is_proxy"`
		Proxy      string `json:"proxy"`
		Token      string `json:"token"`
		LogGroupId string `json:"log_group_id"`
	}

	var cfg tgCfg

	err = config.Scan(&cfg)
	if err != nil {
		panic(err)
	}

	tg := robot.NewITelegram(cfg.IsProxy, cfg.Proxy, cfg.Token)
	err = tg.Send(context.TODO(), robot.Msg{
		Content: "hello world",
		Type:    robot.MsgTypeText,
		Mode:    robot.ModeHtml,
	}, robot.AcceptObj{
		Type:    robot.AcceptTypeGroup,
		GroupId: cfg.LogGroupId,
	})
	if err != nil {
		panic(err)
	}
}
