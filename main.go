package main

import (
	"log"

	"github.com/MehmoodNadeemkhan1/email/config"
	"github.com/MehmoodNadeemkhan1/email/model"
	"github.com/MehmoodNadeemkhan1/email/service"
	"github.com/MehmoodNadeemkhan1/email/utility"
	"github.com/gofiber/fiber/v2"
)

func main() {
	loadConfig, err := config.LoadConfig(".")
	if err != nil {
		log.Fatalf("Error loading config: %v", err)
	}
	log.Printf("Loaded Config: FromEmail=%s, SMTPHost=%s, SMTPPort=%s",
		loadConfig.FromEmail,
		loadConfig.SMTPHost,
		loadConfig.SMTPPort,
	)
	app := fiber.New()
	emailService := service.NewEmailService()

	// Routes
	app.Post("/send-email", func(c *fiber.Ctx) error {
		var emailReq model.EmailRequest

		if err := c.BodyParser(&emailReq); err != nil {
			return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
				"error": "Invalid request body",
			})
		}

		if err := emailService.SendEmailSimple(emailReq.To, emailReq.Subject, emailReq.Body, loadConfig); err != nil {
			return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
				"error":   "Failed to send email",
				"details": err.Error(),
			})
		}

		return c.JSON(fiber.Map{
			"message": "Email sent successfully",
		})
	})

	app.Post("/send-html-email", func(c *fiber.Ctx) error {
		var emailReq model.EmailRequest
		if err := c.BodyParser(&emailReq); err != nil {
			return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
				"error": "Invalid request body",
			})
		}

		if err := emailService.SendHTMLEmail(emailReq.To, emailReq.Subject, emailReq.Body, loadConfig); err != nil {
			return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
				"error":   "Failed to send HTML email",
				"details": err.Error(),
			})
		}
		return c.JSON(fiber.Map{
			"message": "HTML email sent successfully",
		})
	})

	app.Post("/send-html-template-email", func(c *fiber.Ctx) error {
		var emailReq model.EmailWithTemplateRequestBody
		if err := c.BodyParser(&emailReq); err != nil {
			return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
				"error": "Invalid request body",
			})
		}
		if err := emailService.SendHTMLTemplateEmail(emailReq.To, emailReq.Subject, emailReq.Template, emailReq.Vars, loadConfig); err != nil {
			return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
				"error":   "Failed to send HTML email",
				"details": err.Error(),
			})
		}
		return c.JSON(fiber.Map{
			"message": "HTML Template email sent successfully",
		})
	})

	// start worker
	utility.JobWorker(emailService)

	app.Post("/send-html-template-email-queue-specific", func(c *fiber.Ctx) error {
		var emailReq model.EmailWithTemplateRequestBody
		if err := c.BodyParser(&emailReq); err != nil {
			return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
				"error": "Invalid request body",
			})
		}

		go utility.SendEmailRequest(emailReq, emailService, loadConfig)

		return c.JSON(fiber.Map{
			"message": "Email queued successfully! It will be sent in background.",
		})
	})

	app.Post("/send-html-template-email-queue", func(c *fiber.Ctx) error {
		var emailReq model.EmailWithTemplateRequestBody
		if err := c.BodyParser(&emailReq); err != nil {
			return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
				"error": "Invalid request body",
			})
		}

		utility.EmailJobQueue <- model.EmailJob{
			To:       emailReq.To,
			Subject:  emailReq.Subject,
			Template: emailReq.Template,
			Vars:     emailReq.Vars,
			Cfg:      loadConfig,
		}

		return c.JSON(fiber.Map{
			"message": "Email queued successfully! It will be sent in background.",
		})
	})

	log.Fatal(app.Listen(":8000"))
}
