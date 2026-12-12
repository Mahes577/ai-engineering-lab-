package auth

import (
    "context"
    "crypto/tls"
    "fmt"
    "net"
    "net/mail"
    "net/smtp"
    "net/url"
    "strings"
    "time"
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
        address: net.JoinHostPort(host, port),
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

    dialer := &net.Dialer{Timeout: 10 * time.Second}
    conn, err := dialer.DialContext(ctx, "tcp", s.address)
    if err != nil { return fmt.Errorf("connect to verification SMTP server: %w", err) }
    defer conn.Close()

    deadline := time.Now().Add(15 * time.Second)
    if contextDeadline, ok := ctx.Deadline(); ok && contextDeadline.Before(deadline) {
        deadline = contextDeadline
    }
    if err := conn.SetDeadline(deadline); err != nil { return fmt.Errorf("set SMTP deadline: %w", err) }
    stopCancellation := context.AfterFunc(ctx, func() { _ = conn.Close() })
    defer stopCancellation()

    client, err := smtp.NewClient(conn, s.host)
    if err != nil { return fmt.Errorf("initialize verification SMTP client: %w", err) }
    defer client.Close()

    if _, supported, extensionErr := client.Extension("STARTTLS"); extensionErr != nil {
        return fmt.Errorf("check SMTP STARTTLS support: %w", extensionErr)
    } else if !supported {
        return fmt.Errorf("verification SMTP server does not advertise STARTTLS")
    }
    if err := client.StartTLS(&tls.Config{ServerName: s.host, MinVersion: tls.VersionTLS12}); err != nil {
        return fmt.Errorf("start TLS for verification SMTP: %w", err)
    }

    if s.username != "" {
        if err := client.Auth(smtp.PlainAuth("", s.username, s.password, s.host)); err != nil {
            return fmt.Errorf("authenticate verification SMTP client: %w", err)
        }
    }
    if err := client.Mail(from.Address); err != nil { return fmt.Errorf("set verification sender: %w", err) }
    if err := client.Rcpt(to.Address); err != nil { return fmt.Errorf("set verification recipient: %w", err) }
    writer, err := client.Data()
    if err != nil { return fmt.Errorf("open verification email body: %w", err) }
    if _, err = writer.Write(message); err != nil {
        _ = writer.Close()
        return fmt.Errorf("write verification email: %w", err)
    }
    if err = writer.Close(); err != nil { return fmt.Errorf("finish verification email: %w", err) }
    if err = client.Quit(); err != nil { return fmt.Errorf("complete verification SMTP session: %w", err) }
    return nil
}
