package service

import (
	"github.com/MehmoodNadeemkhan1/email/config"
	"github.com/MehmoodNadeemkhan1/email/model"
)

type IEmailService interface {
	SendEmailSimple(to []string, subject string, body string, cfg config.Config) error
	SendHTMLEmail(to []string, subject string, htmlBody string, cfg config.Config) error
	SendHTMLTemplateEmail(to []string, subject string, htmltemplate string, vars map[string]string, cfg config.Config) error
	QueueEmailJobGoRoutines(emailJob model.EmailJob) error
}
