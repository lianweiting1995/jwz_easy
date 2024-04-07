package robot

import (
	"context"
	"crypto/tls"
	"errors"
	tgbotapi "github.com/go-telegram-bot-api/telegram-bot-api"
	"net/http"
	"net/url"
	"strconv"
)

type Telegram struct {
	Proxy      bool
	ProxyUrl   string
	RobotToken string
}

func (t Telegram) initBot() (*tgbotapi.BotAPI, error) {
	var client http.Client
	if t.Proxy {
		if t.ProxyUrl == "" {
			return nil, errors.New("proxy url is empty")
		}
		pUrl, err := url.Parse(t.ProxyUrl)
		if err != nil {
			return nil, err
		}
		client = http.Client{
			Transport: &http.Transport{
				// 跳过 https 验证
				TLSClientConfig: &tls.Config{InsecureSkipVerify: true},
				Proxy:           http.ProxyURL(pUrl),
			},
		}
	} else {
		client = http.Client{}
	}

	return tgbotapi.NewBotAPIWithClient(t.RobotToken, &client)
}

func (t Telegram) Send(ctx context.Context, msg Msg, acceptObj AcceptObj) error {
	bot, err := t.initBot()
	if err != nil {
		return err
	}

	var chatId int
	switch acceptObj.Type {
	case AcceptTypeUser:
		chatId, err = strconv.Atoi(acceptObj.Uid)
	case AcceptTypeGroup:
		chatId, err = strconv.Atoi(acceptObj.GroupId)
	default:
		return errors.New("invalid user type")
	}
	if err != nil {
		return err
	}
	msgCfg, err := t.getCfg(msg, chatId)
	if err != nil {
		return err
	}
	_, err = bot.Send(msgCfg)

	return err
}

func (t Telegram) getCfg(msg Msg, chatId int) (*tgbotapi.MessageConfig, error) {
	var msgCfg tgbotapi.MessageConfig
	switch msg.Type {
	case MsgTypeText:
		msgCfg = tgbotapi.NewMessage(int64(chatId), msg.Content)
	case MsgTypeBtn:
		msgCfg = tgbotapi.NewMessage(int64(chatId), msg.Content)
		msgCfg.ReplyMarkup = tgbotapi.NewInlineKeyboardMarkup(msg.TgBtn...)
	default:
		return nil, errors.New("invalid type")
	}
	msgCfg.ParseMode = msg.Mode

	return &msgCfg, nil
}

// GetUpdates 获取数据
func (t Telegram) GetUpdates() ([]tgbotapi.Update, error) {
	bot, err := t.initBot()
	if err != nil {
		return nil, err
	}
	updateCfg := tgbotapi.NewUpdate(0)
	return bot.GetUpdates(updateCfg)
}

type ITelegram interface {
	IRobot
	GetUpdates() ([]tgbotapi.Update, error)
}

func NewITelegram(proxy bool, proxyUrl, RobotToken string) ITelegram {
	return Telegram{
		Proxy:      proxy,
		ProxyUrl:   proxyUrl,
		RobotToken: RobotToken,
	}
}
