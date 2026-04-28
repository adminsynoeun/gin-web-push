package main

import (
	"crypto/tls"
	"fmt"
	"os"
	"strconv"

	"github.com/joho/godotenv"
	gomail "gopkg.in/gomail.v2"
)

func main() {
	if err := godotenv.Load(".env"); err != nil {
		fmt.Println("Error loading .env file:", err)
	}

	host := os.Getenv("SMTP_HOST")
	portStr := os.Getenv("SMTP_PORT")
	port, err := strconv.Atoi(portStr)
	if err != nil {
		fmt.Println("Port error:", err)
		return
	}
	user := os.Getenv("SMTP_USER")
	pass := os.Getenv("SMTP_PASS")
	from := os.Getenv("SMTP_FROM")

	fmt.Printf("Host: %q\nPort: %d\nUser: %q\nPass: %q\nFrom: %q\n", host, port, user, pass, from)

	msg := gomail.NewMessage()
	msg.SetHeader("From", from)
	msg.SetHeader("To", "test@example.com")
	msg.SetHeader("Subject", "Test")
	msg.SetBody("text/plain", "This is a test")

	d := gomail.NewDialer(host, port, user, pass)
	d.TLSConfig = &tls.Config{ServerName: host, InsecureSkipVerify: false}

	err = d.DialAndSend(msg)
	if err != nil {
		fmt.Println("Mail error:", err)
	} else {
		fmt.Println("Success")
	}
}
