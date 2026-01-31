package model

import "github.com/MehmoodNadeemkhan1/email/config"

type EmailRequest struct {
	To      []string `json:"to"`
	Subject string   `json:"subject"`
	Body    string   `json:"body"`
}

type EmailWithTemplateRequestBody struct {
	To       []string          `json:"to"`
	Subject  string            `json:"subject"`
	Template string            `json:"template"`
	Vars     map[string]string `json:"vars"`
}

type EmailJob struct {
	To       []string
	Subject  string
	Template string
	Vars     map[string]string
	Cfg      config.Config
}
