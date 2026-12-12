package auth

import (
    "context"
    "fmt"
    "net/mail"
    "net/smtp"
    "net/url"
    "strings"
)

type VerificationEmailSender interface {
    SendVerification(ctx context.Context, email, displayName, token string) error
}

type SMTPEmailSender struct {
    address string
    host string
    username string
    password string
    from string
    appBaseURL string
}

func NewSMTPEmailSender(host, port, username, password, from, appBaseURL string) *SMTPEmailSender {
    return &SMTPEmailSender{
        address: host + ":" + port,
        host: host,
        username: username,
        password: password,
        from: from,
        appBaseURL: strings.TrimRight(appBaseURL, "/"),
    }
}

func (s *SMTPEmailSender) SendVerification(ctx context.Context, email, displayName, token string) error {
    if err := ctx.Err(); err != nil { return err }
    from, err := mail.ParseAddress(s.from)
    if err != nil { return fmt.Errorf("invalid verification sender address: %w", err) }
    to, err := mail.ParseAddress(email)
    if err != nil { return fmt.Errorf("invalid recipient address: %w", err) }
    link := s.appBaseURL + "/verify-email?token=" + url.QueryEscape(token)
    subject := "Verify your AI Engineering Lab email"
    body := fmt.Sprintf("Hello %s,\n\nVerify your email address using this one-time link (valid for 24 hours):\n%s\n\nIf you did not create this account, you can ignore this message.\n", displayName, link)
    message := []byte("From: " + from.String() + "\r\n" +
        "To: " + to.String() + "\r\n" +
        "Subject: " + subject + "\r\n" +
        "MIME-Version: 1.0\r\n" +
        "Content-Type: text/plain; charset=UTF-8\r\n" +
        "\r\n" + strings.ReplaceAll(body, "\n", "\r\n"))
    var smtpAuth smtp.Auth
    if s.username != "" {
        smtpAuth = smtp.PlainAuth("", s.username, s.password, s.host)
    }
    if err := ctx.Err(); err != nil { return err }
    if err := smtp.SendMail(s.address, smtpAuth, from.Address, []string{to.Address}, message); err != nil {
        return fmt.Errorf("send verification email: %w", err)
    }
    return nil
}
