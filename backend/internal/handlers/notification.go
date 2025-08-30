package handlers

import (
	"strconv"

	"github.com/gofiber/fiber/v2"
	"github.com/spaciery/lcms/internal/models"
	"github.com/spaciery/lcms/internal/services"
	"github.com/spaciery/lcms/internal/utils"
)

type NotificationHandler struct {
	emailService *services.EmailService
	caseService  *services.CaseService
}

func NewNotificationHandler(emailService *services.EmailService, caseService *services.CaseService) *NotificationHandler {
	return &NotificationHandler{
		emailService: emailService,
		caseService:  caseService,
	}
}

func (h *NotificationHandler) SendNotification(c *fiber.Ctx) error {
	caseID, err := strconv.Atoi(c.Params("id"))
	if err != nil {
		return c.Status(400).JSON(utils.ErrorResponse("Invalid case ID"))
	}

	var req models.NotificationRequest
	if err := c.BodyParser(&req); err != nil {
		return c.Status(400).JSON(utils.ErrorResponse("Invalid request body"))
	}

	userID := c.Locals("user_id").(uint)
	userRole := c.Locals("user_role").(string)

	// Verify case exists and user has access
	_, err = h.caseService.GetCaseByID(uint(caseID), userID, userRole)
	if err != nil {
		return c.Status(404).JSON(utils.ErrorResponse("Case not found or access denied"))
	}

	// Send email notifications
	err = h.emailService.SendMultipleEmails(req.Recipients, req.Subject, req.Message)
	if err != nil {
		return c.Status(500).JSON(utils.ErrorResponse("Failed to send notifications"))
	}

	return c.JSON(utils.SuccessResponse("Notifications sent successfully", nil))
}
