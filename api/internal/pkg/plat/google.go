package plat

import (
	"crypto/tls"
	"encoding/json"
	"fmt"
	"net"
	"net/http"
	"net/smtp"
	"net/url"
	"strings"
	"time"
	"ugc/api/internal/pkg/config"
)

/**
 *
 *  User: xuqing
 *  Date: 2025/10/9 15:30
 *  Email: 544730126@qq.com
 *  Project: api
 *  Action: 谷歌库
 *
 */

type GoogleUserInfo struct {
	GoogleUserId string `json:"sub"`
	Email        string `json:"email"`
	UserName     string `json:"name"`
	Picture      string `json:"picture"`
	Locale       string `json:"locale"`
}

// GoogleToken2UserData Token换用户信息
func GoogleToken2UserData(authCode string) (*GoogleUserInfo, error) {
	var client *http.Client
	if config.GetConfig().Proxy == "" {
		client = &http.Client{}
	} else {
		client = &http.Client{
			Transport: &http.Transport{
				Proxy: func(request *http.Request) (url *url.URL, err error) {
					return url.Parse(config.GetConfig().Proxy)
				},
			},
		}
	}
	req, err := http.NewRequest("GET", config.GetConfig().Google.UserInfoURL, nil)
	if err != nil {
		return nil, err
	}
	req.Header.Add("Authorization", fmt.Sprintf("Bearer %s", authCode))

	res, err := client.Do(req)
	if err != nil {
		return nil, err
	}
	defer res.Body.Close()
	var data GoogleUserInfo
	if err := json.NewDecoder(res.Body).Decode(&data); err != nil {
		return nil, err
	}
	return &data, nil
}

// GoogleEmailSend 发送邮件
func GoogleEmailSend(to, subject, content string) error {
	cfg := config.GetConfig()
	username := cfg.Google.EmailDomain
	password := cfg.Google.EmailDomainCode
	proxyAddr := strings.TrimSpace(cfg.Proxy)

	const (
		smtpHost = "smtp.gmail.com"
		smtpPort = "465"
	)

	addr := smtpHost + ":" + smtpPort
	var conn net.Conn
	var err error

	if proxyAddr != "" {
		// 代理模式
		conn, err = connectViaProxy(proxyAddr, addr)
		if err != nil {
			return err
		}
	} else {
		// 直连
		conn, err = tls.Dial("tcp", addr, &tls.Config{
			ServerName: smtpHost,
		})
		if err != nil {
			return fmt.Errorf("link Gmail error: %v", err)
		}
	}

	// 构造 SMTP 客户端
	c, err := smtp.NewClient(conn, smtpHost)
	if err != nil {
		return fmt.Errorf("SMTP create error: %v", err)
	}
	defer c.Quit()

	// 登录认证
	auth := smtp.PlainAuth("", username, password, smtpHost)
	if err := c.Auth(auth); err != nil {
		return fmt.Errorf("gmail authentication failed: %v", err)
	}

	// 构造邮件头与正文
	msg := buildMessage(username, to, subject, content)

	// 发送邮件
	if err := c.Mail(username); err != nil {
		return fmt.Errorf("MAIL FROM error: %v", err)
	}
	if err := c.Rcpt(to); err != nil {
		return fmt.Errorf("RCPT TO error: %v", err)
	}
	w, err := c.Data()
	if err != nil {
		return fmt.Errorf("DATA error: %v", err)
	}
	if _, err = w.Write([]byte(msg)); err != nil {
		return fmt.Errorf("write error: %v", err)
	}
	if err := w.Close(); err != nil {
		return fmt.Errorf("close error: %v", err)
	}
	return nil
}

// 构建 MIME 邮件内容
func buildMessage(from, to, subject, html string) string {
	return fmt.Sprintf("From: %s\r\nTo: %s\r\nSubject: %s\r\nMIME-Version: 1.0\r\nContent-Type: text/html; charset=UTF-8\r\n\r\n%s",
		from, to, subject, html)
}

// 通过 HTTP 代理创建到 Gmail 的加密隧道
func connectViaProxy(proxyAddr, target string) (net.Conn, error) {
	proxyURL, err := url.Parse(proxyAddr)
	if err != nil {
		return nil, fmt.Errorf("proxy address resolution error: %v", err)
	}
	conn, err := net.DialTimeout("tcp", proxyURL.Host, 10*time.Second)
	if err != nil {
		return nil, fmt.Errorf("connection proxy failed: %v", err)
	}
	// 发起 CONNECT 隧道
	req := fmt.Sprintf("CONNECT %s HTTP/1.1\r\nHost: %s\r\n\r\n", target, target)
	if _, err := conn.Write([]byte(req)); err != nil {
		conn.Close()
		return nil, fmt.Errorf("sending a CONNECT request failed: %v", err)
	}
	buf := make([]byte, 1024)
	conn.SetReadDeadline(time.Now().Add(5 * time.Second))
	n, err := conn.Read(buf)
	if err != nil {
		conn.Close()
		return nil, fmt.Errorf("read agent response failed: %v", err)
	}
	resp := string(buf[:n])
	if !strings.Contains(resp, "200") {
		conn.Close()
		return nil, fmt.Errorf("the agent returns an error response: %s", resp)
	}
	// 升级为 TLS 连接
	tlsConn := tls.Client(conn, &tls.Config{ServerName: "smtp.gmail.com"})
	return tlsConn, nil
}
