package mail

import (
	"bytes"
	"fmt"
	"html/template"
	"net/smtp"
	"os"
)

// SMTPConfig SMTP 配置
type SMTPConfig struct {
	Host     string
	Port     int
	Username string
	Password string
	From     string
	FromName string
}

// EmailService 邮件服务
type EmailService struct {
	config *SMTPConfig
}

// NewEmailService 创建邮件服务
func NewEmailService() *EmailService {
	config := &SMTPConfig{
		Host:     os.Getenv("SMTP_HOST"),
		Port:     587,
		Username: os.Getenv("SMTP_USER"),
		Password: os.Getenv("SMTP_PASSWORD"),
		From:     os.Getenv("SMTP_FROM"),
		FromName: "NeuraVault",
	}
	
	return &EmailService{
		config: config,
	}
}

// SendEmail 发送邮件
func (s *EmailService) SendEmail(to, subject, htmlContent string) error {
	if s.config.Host == "" {
		// SMTP 未配置，跳过发送
		return nil
	}
	
	// 构建邮件内容
	body := bytes.NewBufferString("")
	body.WriteString(fmt.Sprintf("From: %s <%s>\r\n", s.config.FromName, s.config.From))
	body.WriteString(fmt.Sprintf("To: %s\r\n", to))
	body.WriteString(fmt.Sprintf("Subject: %s\r\n", subject))
	body.WriteString("MIME-Version: 1.0\r\n")
	body.WriteString("Content-Type: text/html; charset=UTF-8\r\n")
	body.WriteString("\r\n")
	body.WriteString(htmlContent)
	
	// 连接 SMTP 服务器
	addr := fmt.Sprintf("%s:%d", s.config.Host, s.config.Port)
	auth := smtp.PlainAuth("", s.config.Username, s.config.Password, s.config.Host)
	
	err := smtp.SendMail(
		addr,
		auth,
		s.config.From,
		[]string{to},
		body.Bytes(),
	)
	
	return err
}

// SendWelcomeEmail 发送欢迎邮件
func (s *EmailService) SendWelcomeEmail(to, username string) error {
	subject := "欢迎加入 NeuraVault！"
	
	data := map[string]string{
		"Username": username,
	}
	
	htmlContent, err := renderTemplate(welcomeTemplate, data)
	if err != nil {
		return err
	}
	
	return s.SendEmail(to, subject, htmlContent)
}

// SendPurchaseNotification 发送购买通知
func (s *EmailService) SendPurchaseNotification(to, assetTitle, buyerName string, amount int64) error {
	subject := "您的资源被购买了！"
	
	data := map[string]string{
		"AssetTitle": assetTitle,
		"BuyerName":  buyerName,
		"Amount":     fmt.Sprintf("%d", amount),
	}
	
	htmlContent, err := renderTemplate(purchaseTemplate, data)
	if err != nil {
		return err
	}
	
	return s.SendEmail(to, subject, htmlContent)
}

// SendReviewNotification 发送审核通知
func (s *EmailService) SendReviewNotification(to, assetTitle, status, reason string) error {
	subject := fmt.Sprintf("您的资源审核结果：%s", status)
	
	data := map[string]string{
		"AssetTitle": assetTitle,
		"Status":     status,
		"Reason":     reason,
	}
	
	htmlContent, err := renderTemplate(reviewTemplate, data)
	if err != nil {
		return err
	}
	
	return s.SendEmail(to, subject, htmlContent)
}

// SendPasswordReset 发送密码重置邮件
func (s *EmailService) SendPasswordReset(to, username, resetLink string) error {
	subject := "重置您的 NeuraVault 密码"
	
	data := map[string]string{
		"Username":  username,
		"ResetLink": resetLink,
	}
	
	htmlContent, err := renderTemplate(resetTemplate, data)
	if err != nil {
		return err
	}
	
	return s.SendEmail(to, subject, htmlContent)
}

func renderTemplate(tmpl string, data interface{}) (string, error) {
	t, err := template.New("email").Parse(tmpl)
	if err != nil {
		return "", err
	}
	
	var buf bytes.Buffer
	if err := t.Execute(&buf, data); err != nil {
		return "", err
	}
	
	return buf.String(), nil
}

var welcomeTemplate = `
<!DOCTYPE html>
<html>
<head>
    <meta charset="UTF-8">
    <style>
        body { font-family: Arial, sans-serif; line-height: 1.6; color: #333; }
        .container { max-width: 600px; margin: 0 auto; padding: 20px; }
        .header { background: linear-gradient(135deg, #667eea 0%, #764ba2 100%); color: white; padding: 30px; text-align: center; border-radius: 8px 8px 0 0; }
        .content { background: #f9f9f9; padding: 30px; border-radius: 0 0 8px 8px; }
        .button { display: inline-block; padding: 12px 30px; background: #667eea; color: white; text-decoration: none; border-radius: 5px; margin-top: 20px; }
        .footer { text-align: center; margin-top: 30px; color: #999; font-size: 12px; }
    </style>
</head>
<body>
    <div class="container">
        <div class="header">
            <h1>🎉 欢迎加入 NeuraVault!</h1>
        </div>
        <div class="content">
            <p>亲爱的 {{.Username}},</p>
            <p>感谢您注册 NeuraVault！我们很高兴您加入我们这个 AI 创作社区。</p>
            <p>现在您可以：</p>
            <ul>
                <li>探索数千个高质量 AI 生成资源</li>
                <li>上传和分享您的创作</li>
                <li>通过销售获得收益</li>
                <li>与其他创作者交流学习</li>
            </ul>
            <p style="text-align: center;">
                <a href="https://neuravault.com/assets" class="button">开始探索</a>
            </p>
            <p>如果您有任何问题，请随时联系我们的支持团队。</p>
            <p>祝您使用愉快！</p>
            <p>NeuraVault 团队</p>
        </div>
        <div class="footer">
            <p>© 2024 NeuraVault. All rights reserved.</p>
        </div>
    </div>
</body>
</html>
`

var purchaseTemplate = `
<!DOCTYPE html>
<html>
<head>
    <meta charset="UTF-8">
    <style>
        body { font-family: Arial, sans-serif; line-height: 1.6; color: #333; }
        .container { max-width: 600px; margin: 0 auto; padding: 20px; }
        .header { background: linear-gradient(135deg, #11998e 0%, #38ef7d 100%); color: white; padding: 30px; text-align: center; border-radius: 8px 8px 0 0; }
        .content { background: #f9f9f9; padding: 30px; border-radius: 0 0 8px 8px; }
        .stats { background: white; padding: 20px; margin: 20px 0; border-radius: 5px; }
        .stat-item { margin: 10px 0; }
        .stat-label { color: #666; }
        .stat-value { font-size: 24px; font-weight: bold; color: #11998e; }
        .footer { text-align: center; margin-top: 30px; color: #999; font-size: 12px; }
    </style>
</head>
<body>
    <div class="container">
        <div class="header">
            <h1>💰 资源售出通知</h1>
        </div>
        <div class="content">
            <p>好消息！您的资源刚刚被购买了。</p>
            <div class="stats">
                <div class="stat-item">
                    <div class="stat-label">资源名称</div>
                    <div><strong>{{.AssetTitle}}</strong></div>
                </div>
                <div class="stat-item">
                    <div class="stat-label">购买者</div>
                    <div>{{.BuyerName}}</div>
                </div>
                <div class="stat-item">
                    <div class="stat-label">获得积分</div>
                    <div class="stat-value">+{{.Amount}}</div>
                </div>
            </div>
            <p>积分已添加到您的账户，您现在可以使用这些积分购买其他资源或提现。</p>
            <p style="text-align: center;">
                <a href="https://neuravault.com/creator-center" style="display: inline-block; padding: 12px 30px; background: #11998e; color: white; text-decoration: none; border-radius: 5px; margin-top: 20px;">查看创作者中心</a>
            </p>
        </div>
        <div class="footer">
            <p>© 2024 NeuraVault. All rights reserved.</p>
        </div>
    </div>
</body>
</html>
`

var reviewTemplate = `
<!DOCTYPE html>
<html>
<head>
    <meta charset="UTF-8">
    <style>
        body { font-family: Arial, sans-serif; line-height: 1.6; color: #333; }
        .container { max-width: 600px; margin: 0 auto; padding: 20px; }
        .header { {{if eq .Status "approved"}}background: linear-gradient(135deg, #11998e 0%, #38ef7d 100%);{{else}}background: linear-gradient(135deg, #eb3349 0%, #f45c43 100%);{{end}} color: white; padding: 30px; text-align: center; border-radius: 8px 8px 0 0; }
        .content { background: #f9f9f9; padding: 30px; border-radius: 0 0 8px 8px; }
        .status { font-size: 24px; font-weight: bold; margin: 20px 0; }
        .reason { background: white; padding: 15px; margin: 20px 0; border-left: 4px solid #667eea; }
        .button { display: inline-block; padding: 12px 30px; background: #667eea; color: white; text-decoration: none; border-radius: 5px; margin-top: 20px; }
        .footer { text-align: center; margin-top: 30px; color: #999; font-size: 12px; }
    </style>
</head>
<body>
    <div class="container">
        <div class="header">
            <h1>{{if eq .Status "approved"}}✅ 审核通过{{else}}❌ 审核未通过{{end}}</h1>
        </div>
        <div class="content">
            <p>您的资源审核结果已出：</p>
            <p><strong>{{.AssetTitle}}</strong></p>
            <div class="status" style="color: {{if eq .Status "approved"}}#11998e{{else}}#eb3349{{end}};">
                {{.Status}}
            </div>
            {{if eq .Status "rejected"}}
            <div class="reason">
                <strong>原因：</strong>
                <p>{{.Reason}}</p>
            </div>
            <p>请根据上述原因修改后重新提交。</p>
            {{else}}
            <p>恭喜！您的资源现已发布，其他用户可以浏览和购买了。</p>
            {{end}}
            <p style="text-align: center;">
                <a href="https://neuravault.com/creator-center" class="button">查看我的资源</a>
            </p>
        </div>
        <div class="footer">
            <p>© 2024 NeuraVault. All rights reserved.</p>
        </div>
    </div>
</body>
</html>
`

var resetTemplate = `
<!DOCTYPE html>
<html>
<head>
    <meta charset="UTF-8">
    <style>
        body { font-family: Arial, sans-serif; line-height: 1.6; color: #333; }
        .container { max-width: 600px; margin: 0 auto; padding: 20px; }
        .header { background: linear-gradient(135deg, #667eea 0%, #764ba2 100%); color: white; padding: 30px; text-align: center; border-radius: 8px 8px 0 0; }
        .content { background: #f9f9f9; padding: 30px; border-radius: 0 0 8px 8px; }
        .button { display: inline-block; padding: 15px 40px; background: #667eea; color: white; text-decoration: none; border-radius: 5px; margin-top: 20px; font-weight: bold; }
        .warning { background: #fff3cd; border-left: 4px solid #ffc107; padding: 15px; margin: 20px 0; }
        .footer { text-align: center; margin-top: 30px; color: #999; font-size: 12px; }
    </style>
</head>
<body>
    <div class="container">
        <div class="header">
            <h1>🔐 密码重置请求</h1>
        </div>
        <div class="content">
            <p>亲爱的 {{.Username}},</p>
            <p>我们收到重置您账户密码的请求。点击以下按钮重置密码：</p>
            <p style="text-align: center;">
                <a href="{{.ResetLink}}" class="button">重置密码</a>
            </p>
            <p>或直接复制以下链接到浏览器：</p>
            <p style="word-break: break-all; color: #667eea;">{{.ResetLink}}</p>
            <div class="warning">
                <strong>⚠️ 安全提示：</strong>
                <ul>
                    <li>该链接 1 小时后失效</li>
                    <li>如果您没有请求重置密码，请忽略此邮件</li>
                    <li>不要将此链接分享给任何人</li>
                </ul>
            </div>
        </div>
        <div class="footer">
            <p>© 2024 NeuraVault. All rights reserved.</p>
        </div>
    </div>
</body>
</html>
`
