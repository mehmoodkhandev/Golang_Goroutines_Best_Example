package service

import (
	"bytes"
	"html/template"
	"log"
	"net/smtp"

	"github.com/MehmoodNadeemkhan1/email/config"
	"github.com/MehmoodNadeemkhan1/email/model"
	"golang.org/x/text/message"
)

type emailService struct{}

// QueueEmailJobGoRoutines implements IEmailService.
func (e *emailService) QueueEmailJobGoRoutines(emailJob model.EmailJob) error {
	auth := smtp.PlainAuth(
		"",
		emailJob.Cfg.FromEmail,
		emailJob.Cfg.FromEmailPassword,
		emailJob.Cfg.SMTPHost,
	)

	tmpl, err := template.ParseFiles("./Templates/" + emailJob.Template + ".html")
	if err != nil {
		log.Printf("Error parsing template: %v", err)
		return err
	}

	var rendered bytes.Buffer
	if err := tmpl.Execute(&rendered, emailJob.Vars); err != nil {
		log.Printf("Error executing template: %v", err)
		return err
	}
	headers := "MIME-version: 1.0;\nContent-Type: text/html; charset=\"UTF-8\";\n"
	message := "Subject:" + message.NewPrinter(message.MatchLanguage("en")).Sprintf("%s", emailJob.Subject) + "\n" + headers + "\n\n" + rendered.String()
	err = smtp.SendMail(
		emailJob.Cfg.SMTPHost+":"+emailJob.Cfg.SMTPPort,
		auth,
		emailJob.Cfg.FromEmail,
		emailJob.To,
		[]byte(message),
	)
	if err != nil {
		log.Printf("Error sending HTML template email: %v", err)
		return err
	}

	log.Printf("HTML template email successfully sent to: %v", emailJob.To)
	return nil
}

// SendHTMLTemplateEmail implements IEmailService.
func (e *emailService) SendHTMLTemplateEmail(to []string, subject string, htmltemplate string, vars map[string]string, cfg config.Config) error {
	auth := smtp.PlainAuth(
		"",
		cfg.FromEmail,
		cfg.FromEmailPassword,
		cfg.SMTPHost,
	)

	tmpl, err := template.ParseFiles("./Templates/" + htmltemplate + ".html")
	if err != nil {
		log.Printf("Error parsing template: %v", err)
		return err
	}

	var rendered bytes.Buffer
	if err := tmpl.Execute(&rendered, vars); err != nil {
		log.Printf("Error executing template: %v", err)
		return err
	}
	headers := "MIME-version: 1.0;\nContent-Type: text/html; charset=\"UTF-8\";\n"
	message := "Subject:" + message.NewPrinter(message.MatchLanguage("en")).Sprintf("%s", subject) + "\n" + headers + "\n\n" + rendered.String()
	err = smtp.SendMail(
		cfg.SMTPHost+":"+cfg.SMTPPort,
		auth,
		cfg.FromEmail,
		to,
		[]byte(message),
	)
	if err != nil {
		log.Printf("Error sending HTML template email: %v", err)
		return err
	}

	log.Printf("HTML template email successfully sent to: %v", to)
	return nil

}

// SendEmailSimple implements IEmailService.
func (e *emailService) SendEmailSimple(to []string, subject string, body string, cfg config.Config) error {
	auth := smtp.PlainAuth(
		"",
		cfg.FromEmail,
		cfg.FromEmailPassword,
		cfg.SMTPHost,
	)

	message := "Subject: " + subject + "\n\n" + body

	err := smtp.SendMail(
		cfg.SMTPHost+":"+cfg.SMTPPort,
		auth,
		cfg.FromEmail,
		to,
		[]byte(message),
	)

	if err != nil {
		log.Printf("Error sending email: %v", err)
		return err
	}

	log.Printf("Email successfully sent to: %v", to)
	return nil
}

// SendHTMLEmail implements IEmailService.
func (e *emailService) SendHTMLEmail(to []string, subject string, htmlBody string, cfg config.Config) error {
	auth := smtp.PlainAuth(
		"",
		cfg.FromEmail,
		cfg.FromEmailPassword,
		cfg.SMTPHost,
	)
	headers := "MIME-version: 1.0;\nContent-Type: text/html; charset=\"UTF-8\";\n"
	message := "Subject: " + subject + "\n" + headers + "\n\n" + htmlBody
	err := smtp.SendMail(
		cfg.SMTPHost+":"+cfg.SMTPPort,
		auth,
		cfg.FromEmail,
		to,
		[]byte(message),
	)
	if err != nil {
		log.Printf("Error sending HTML email: %v", err)
		return err
	}

	log.Printf("HTML email successfully sent to: %v", to)
	return nil
}

func NewEmailService() IEmailService {
	return &emailService{}
}
