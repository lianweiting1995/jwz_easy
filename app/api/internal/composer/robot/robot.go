package robot

import (
	"context"
	tgbotapi "github.com/go-telegram-bot-api/telegram-bot-api"
)

// 消息类型常量
const (
	MsgTypeText = iota // 纯文本
	MsgTypeImg
	MsgTypeBtn // 交互式信息
)

// 发送的用户类型
const (
	AcceptTypeUser = iota
	AcceptTypeGroup
)

// 消息格式
const (
	ModeHtml      = "HTML"
	ModelMarkdown = "Markdown"
)

// 机器人类型
const (
	RobotTypeTG       = iota // TG机器人
	RobotTypeDingDing        // 钉钉机器人
)

type IRobot interface {
	Send(ctx context.Context, msg Msg, acceptObj AcceptObj) error
}

type Msg struct {
	Content string
	Type    int                               // 消息类型
	Mode    string                            // 发送模式：Markdown, HTML
	TgBtn   [][]tgbotapi.InlineKeyboardButton // TG 按钮信息
}

type AcceptObj struct {
	Type    int    // 接收对象，1=用户，2=群组
	Uid     string // 接收的用户ID
	GroupId string // 接收的群组ID
}

type Robot struct {
	handle IRobot
}

func (r Robot) Send(ctx context.Context, msg Msg, acceptObj AcceptObj) error {
	return r.handle.Send(ctx, msg, acceptObj)
}

func NewIRobot(robot IRobot) IRobot {
	return Robot{
		handle: robot,
	}
}
