package verify

import (
	"context"
	"fmt"

	"github.com/gogf/gf/v2/errors/gcode"
	"github.com/gogf/gf/v2/errors/gerror"

	v1 "jwz_easy/app/api/api/verify/v1"
	"jwz_easy/app/api/internal/composer/email"
	"jwz_easy/app/api/internal/helper"
)

var template = `<div><br></div><div style="position: relative;"><includetail><div><br></div><div style="background: #eee">
    <table width="600" border="0" align="center" cellpadding="0" cellspacing="0">
        <tbody>
        <tr>
            <td>
                <div style="background:#fff">
                    <table border="0" cellspacing="0" cellpadding="0">
                        <thead>
                        <tr>
                            <td valign="middle" style="padding-left:30px;background-color:#415A94;color:#fff;padding:20px 40px;font-size: 21px;">%s</td>
                        </tr>
                        </thead>
                        <tbody>
                        <tr style="padding:40px 40px 0 40px;display:table-cell">
                            <td style="font-size:24px;line-height:1.5;color:#000;margin-top:40px">邮箱验证码</td>
                        </tr>
                        <tr>
                            <td style="font-size:14px;color:#333;padding:24px 40px 0 40px">
                                尊敬的用户您好！
                                <br>
                                <br>
                                您的验证码是：%s，请在 5 分钟内进行验证。如果该验证码不为您本人申请，请无视。
                            </td>
                        </tr>
                        <tr style="padding:40px;display:table-cell">
                        </tr>
                        </tbody>
                    </table>
                </div></td>
        </tr>
        </tbody>
    </table>
</div></includetail></div>`

func (c *ControllerV1) EmailSend(ctx context.Context, req *v1.EmailSendReq) (res *v1.EmailSendRes, err error) {
	// 限制发送频率

	v := helper.NewVerify()
	code := v.GenerateCode(6)
	e := email.New()

	err = e.Send(ctx, email.EmailPayload{
		To:          req.Email,
		Subject:     "验证码",
		ContentType: "text/html",
		Data:        []byte(fmt.Sprintf(template, "聚文斋", code)),
	})
	if err != nil {
		return nil, gerror.NewCode(gcode.CodeOperationFailed, "发送失败")
	}
	err = v.Put(ctx, req.Email, code)
	if err != nil {
		return nil, gerror.NewCode(gcode.CodeOperationFailed, err.Error())
	}

	return nil, nil
}
