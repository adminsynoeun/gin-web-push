package providers

import (
	"crypto/tls"
	"fmt"
	"os"
	"strconv"

	appconfig "gin-web-push/config"

	gomail "gopkg.in/gomail.v2"
)

// Mailer sends transactional emails over SMTP.
type Mailer struct{}

// NewMailer constructs a Mailer.
func NewMailer(cfg *appconfig.Config) *Mailer {
	return &Mailer{}
}

// SendPasswordReset sends the forgot-password email containing the raw reset token.
func (m *Mailer) SendPasswordReset(toEmail, rawToken, frontendURL string) error {
	resetLink := fmt.Sprintf("http://localhost:5173/reset-password?token=%s&email=%s", rawToken, toEmail)

	host := os.Getenv("SMTP_HOST")
	port, _ := strconv.Atoi(os.Getenv("SMTP_PORT"))
	user := os.Getenv("SMTP_USER")
	pass := os.Getenv("SMTP_PASS")
	from := os.Getenv("SMTP_FROM")

	if from == "" {
		from = "noreply@yourdomain.com"
	}

	msg := gomail.NewMessage()
	msg.SetHeader("From", from)
	msg.SetHeader("To", toEmail)
	msg.SetHeader("Subject", "Reset Your Password")
	msg.SetBody("text/html", fmt.Sprintf(`
        <div style="font-family:sans-serif;max-width:600px;margin:0 auto">
            <h2>Reset Your Password</h2>
            <p>Click the button below to reset your password. This link expires in 30 minutes.</p>
            <a href="%s" style="background:#d000ff;color:#fff;padding:12px 24px;
               border-radius:8px;text-decoration:none;display:inline-block;">
               Reset Password
            </a>
            <p style="color:#888;font-size:12px;margin-top:20px">
               If you didn't request this, you can safely ignore this email.
            </p>
        </div>
    `, resetLink))

	d := gomail.NewDialer(host, port, user, pass)
	d.TLSConfig = &tls.Config{ServerName: host, InsecureSkipVerify: false}
	
	return d.DialAndSend(msg)
}
