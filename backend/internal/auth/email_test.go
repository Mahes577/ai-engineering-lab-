package auth

import (
    "bufio"
    "context"
    "fmt"
    "net"
    "strings"
    "testing"
    "time"
)

func TestSMTPVerificationRefusesPlaintextServer(t *testing.T) {
    listener, err := net.Listen("tcp", "127.0.0.1:0")
    if err != nil { t.Fatal(err) }
    defer listener.Close()

    serverDone := make(chan struct{})
    go func() {
        defer close(serverDone)
        conn, acceptErr := listener.Accept()
        if acceptErr != nil { return }
        defer conn.Close()
        _, _ = fmt.Fprint(conn, "220 localhost ESMTP\r\n")
        scanner := bufio.NewScanner(conn)
        for scanner.Scan() {
            if strings.HasPrefix(scanner.Text(), "EHLO ") {
                _, _ = fmt.Fprint(conn, "250-localhost\r\n250 HELP\r\n")
                return
            }
        }
    }()

    host, port, err := net.SplitHostPort(listener.Addr().String())
    if err != nil { t.Fatal(err) }
    sender := NewSMTPEmailSender(host, port, "", "", "no-reply@example.test", "https://app.example.test")
    ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
    defer cancel()
    err = sender.SendVerification(ctx, "user@example.test", "Test User", "verification-token")
    if err == nil || !strings.Contains(err.Error(), "STARTTLS") {
        t.Fatalf("expected plaintext SMTP to be rejected for missing STARTTLS, got %v", err)
    }
    <-serverDone
}
