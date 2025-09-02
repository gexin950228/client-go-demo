package utils

import (
	"fmt"
	"gopkg.in/gomail.v2"
	"os"
)

type MailMsg struct {
	UserName    string
	Password    string
	Body        string
	Receiver    string
	Subject     string
	Host        string
	Port        string
	AttachFiles []string
}

type SendNotifyResult struct {
	Status  int64
	Message string
}

func SendMail(mail MailMsg) SendNotifyResult {
	var sendResult SendNotifyResult
	m := gomail.NewMessage()
	m.SetHeader("From", mail.UserName)
	m.SetHeader("To", mail.Receiver)
	m.SetHeader("Subject", mail.Subject)
	m.SetBody("text/plain", mail.Body)
	if len(mail.AttachFiles) > 0 {
		for _, file := range mail.AttachFiles {
			_, err := os.Stat(file)
			if err == nil {
				m.Attach(file)
			}
		}
	}
	d := gomail.NewDialer(mail.Host, 25, mail.UserName, mail.Password)
	if err := d.DialAndSend(m); err != nil {
		fmt.Println(err)
		sendResult.Status = 1
		sendResult.Message = err.Error()
	} else {
		sendResult.Status = 0
		sendResult.Message = "ok"
	}
	return sendResult
}
