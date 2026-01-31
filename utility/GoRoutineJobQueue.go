package utility

import (
	"log"
	"sync"

	"github.com/MehmoodNadeemkhan1/email/config"
	"github.com/MehmoodNadeemkhan1/email/model"
	"github.com/MehmoodNadeemkhan1/email/service"
)

var EmailJobQueue = make(chan model.EmailJob, 100)

func JobWorker(Service service.IEmailService) {
	go func() {
		for emailjob := range EmailJobQueue {
			err := Service.QueueEmailJobGoRoutines(emailjob)
			if err != nil {
				log.Fatalf("Error processing email job: %v", err)
			} else {
				log.Printf("Email job completed for: %v", emailjob.To)
			}
		}

	}()

}

func SendEmailRequest(emailReq model.EmailWithTemplateRequestBody, emailService service.IEmailService, loadconfig config.Config) error {
	emailJobQueue := make(chan model.EmailJob, 10)
	var wg sync.WaitGroup
	wg.Add(1)

	// Worker goroutine
	go func() {
		defer wg.Done()
		for emailjob := range emailJobQueue {
			_ = emailService.QueueEmailJobGoRoutines(emailjob)
		}
	}()

	// Job daldo
	emailJobQueue <- model.EmailJob{
		To:       emailReq.To,
		Subject:  emailReq.Subject,
		Template: emailReq.Template,
		Vars:     emailReq.Vars,
		Cfg:      loadconfig,
	}

	close(emailJobQueue)
	wg.Wait() // yahan rukega jab tak worker kaam finish nahi karega

	return nil
}
