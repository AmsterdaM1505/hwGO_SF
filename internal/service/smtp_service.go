package service

import (
	"crypto/tls"
	"fmt"

	"github.com/go-mail/mail/v2"
)

type SMTPConfig struct {
	Host     string
	Port     int
	User     string
	Password string
}

// newDialer создаёт dialer без TLS для порта 25 (локальный эмулятор)
// и с TLS для стандартных портов (587/465).
func newDialer(cfg SMTPConfig) *mail.Dialer {
	d := mail.NewDialer(cfg.Host, cfg.Port, cfg.User, cfg.Password)
	if cfg.Port == 25 {
		d.StartTLSPolicy = mail.NoStartTLS
	} else {
		d.TLSConfig = &tls.Config{ServerName: cfg.Host}
	}
	return d
}

func SendPaymentEmail(cfg SMTPConfig, to string, amount float64) error {
	m := mail.NewMessage()
	m.SetHeader("From", cfg.User)
	m.SetHeader("To", to)
	m.SetHeader("Subject", "Платеж успешно проведен")
	m.SetBody("text/html", fmt.Sprintf(`<h1>Спасибо за оплату!</h1><p>Сумма: <strong>%.2f RUB</strong></p>`, amount))
	return newDialer(cfg).DialAndSend(m)
}

func SendWelcomeEmail(cfg SMTPConfig, to, username string) error {
	m := mail.NewMessage()
	m.SetHeader("From", cfg.User)
	m.SetHeader("To", to)
	m.SetHeader("Subject", "Добро пожаловать в Bank API")
	m.SetBody("text/html", fmt.Sprintf(
		`<h1>Привет, %s!</h1><p>Вы успешно зарегистрированы в Bank API.</p><small>Это автоматическое уведомление.</small>`,
		username,
	))
	return newDialer(cfg).DialAndSend(m)
}
