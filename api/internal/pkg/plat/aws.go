package plat

import (
	"fmt"
	"ugc/api/internal/pkg/config"

	"gopkg.in/gomail.v2"
)

/**
 *
 *  User: xuqing
 *  Date: 2025/11/26 15:40
 *  Email: 544730126@qq.com
 *  Project: api
 *  Action:
 *
 */

// AwsSendEmail 发送邮件
func AwsSendEmail(to, subject, content string) error {
	sesConfig := config.GetConfig().Aws
	opts := struct {
		To          []string // 收件人
		Cc          []string // 抄送
		Bcc         []string // 密送
		Subject     string   // 主题
		Body        string   // 内容
		ContentType string   // 内容类型: text/plain, text/html
		Attachments []string // 附件路径
	}{
		To:          []string{to},
		Subject:     subject,
		Body:        content,
		ContentType: "text/html",
	}
	// 验证必要参数
	if len(opts.To) == 0 {
		return fmt.Errorf("the recipient cannot be empty")
	}
	if opts.Subject == "" {
		return fmt.Errorf("the subject of the message cannot be empty")
	}
	if opts.Body == "" {
		return fmt.Errorf("the content of the email cannot be empty")
	}
	// 创建邮件消息
	m := gomail.NewMessage()
	// 发件人
	m.SetHeader("From", sesConfig.FromEmail)
	// 收件人
	m.SetHeader("To", opts.To...)
	// 设置主题
	m.SetHeader("Subject", opts.Subject)
	// 设置内容
	m.SetBody(opts.ContentType, opts.Body)
	// 创建拨号器
	d := gomail.NewDialer(sesConfig.SmtpHost, 587, sesConfig.SmtpUsername, sesConfig.SmtpPassword)
	return d.DialAndSend(m)
}
