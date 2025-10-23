package main

import (
	"fmt"
	"net/smtp"
	"sync"
	"time"
)

func emailWorker(id int, cha chan Recipient, wg *sync.WaitGroup) {
	defer wg.Done()
	for recipient := range cha {
		smtpHost := "localhost"
		smtpPort := "1025"
		fromEmail := "vikas.singh@example.com" 
		toEmail := recipient.Email
		// subject := "Email Subject"

		// message := fmt.Sprintf("From: %s\r\nTo: %s\r\nSubject: %s\r\n\r\nThis is the body of the email.\r\nIt can contain multiple lines of text.\r\n", fromEmail, toEmail, subject)
		// msg:= []byte(message)
		msg,err:=executeTemplate(recipient)
		if err != nil {
			fmt.Printf("Error executing template for %s<%s>: %v\n", recipient.Name, recipient.Email, err)
			continue
		}


		err  = smtp.SendMail(smtpHost+":"+smtpPort, nil, fromEmail, []string{toEmail}, []byte(msg))
		if err != nil {
			fmt.Printf("Error sending email to %s<%s>: %v\n", recipient.Name, recipient.Email, err)
			continue
		}
			time.Sleep(1 * time.Second)
		fmt.Printf("id is Sending email to ------- %s<%s> with id %d\n", recipient.Name, recipient.Email, id)
	}
}