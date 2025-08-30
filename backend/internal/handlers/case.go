package handlers

import (
	"strconv"

	"github.com/gofiber/fiber/v2"
	"github.com/spaciery/lcms/internal/models"
	"github.com/spaciery/lcms/internal/services"
	"github.com/spaciery/lcms/internal/utils"
)

type CaseHandler struct {
	caseService *services.CaseService
}

func NewCaseHandler(caseService *services.CaseService) *CaseHandler {
	return &CaseHandler{caseService: caseService}
}

func (h *CaseHandler) CreateCase(c *fiber.Ctx) error {
	var req models.CreateCaseRequest
	if err := c.BodyParser(&req); err != nil {
		return c.Status(400).JSON(utils.ErrorResponse("Invalid request body"))
	}

	userID := c.Locals("user_id").(uint)

	caseItem, err := h.caseService.CreateCase(&req, userID)
	if err != nil {
		return c.Status(400).JSON(utils.ErrorResponse(err.Error()))
	}

	return c.Status(201).JSON(utils.SuccessResponse("Case created successfully", caseItem))
}

func (h *CaseHandler) GetCases(c *fiber.Ctx) error {
	userID := c.Locals("user_id").(uint)
	userRole := c.Locals("user_role").(string)

	page, _ := strconv.Atoi(c.Query("page", "1"))
	limit, _ := strconv.Atoi(c.Query("limit", "10"))

	filters := map[string]string{
		"status":    c.Query("status"),
		"lawyer_id": c.Query("lawyer_id"),
		"client_id": c.Query("client_id"),
	}

	cases, total, err := h.caseService.GetCases(userID, userRole, page, limit, filters)
	if err != nil {
		return c.Status(500).JSON(utils.ErrorResponse("Failed to retrieve cases"))
	}

	return c.JSON(utils.SuccessResponse("Cases retrieved successfully", map[string]interface{}{
		"cases": cases,
		"total": total,
		"page":  page,
		"limit": limit,
	}))
}

func (h *CaseHandler) GetCase(c *fiber.Ctx) error {
	id, err := strconv.Atoi(c.Params("id"))
	if err != nil {
		return c.Status(400).JSON(utils.ErrorResponse("Invalid case ID"))
	}

	userID := c.Locals("user_id").(uint)
	userRole := c.Locals("user_role").(string)

	caseItem, err := h.caseService.GetCaseByID(uint(id), userID, userRole)
	if err != nil {
		return c.Status(404).JSON(utils.ErrorResponse(err.Error()))
	}

	return c.JSON(utils.SuccessResponse("Case retrieved successfully", caseItem))
}

func (h *CaseHandler) UpdateCase(c *fiber.Ctx) error {
	id, err := strconv.Atoi(c.Params("id"))
	if err != nil {
		return c.Status(400).JSON(utils.ErrorResponse("Invalid case ID"))
	}

	var req models.UpdateCaseRequest
	if err := c.BodyParser(&req); err != nil {
		return c.Status(400).JSON(utils.ErrorResponse("Invalid request body"))
	}

	userID := c.Locals("user_id").(uint)
	userRole := c.Locals("user_role").(string)

	caseItem, err := h.caseService.UpdateCase(uint(id), &req, userID, userRole)
	if err != nil {
		return c.Status(400).JSON(utils.ErrorResponse(err.Error()))
	}

	return c.JSON(utils.SuccessResponse("Case updated successfully", caseItem))
}

func (h *CaseHandler) DeleteCase(c *fiber.Ctx) error {
	id, err := strconv.Atoi(c.Params("id"))
	if err != nil {
		return c.Status(400).JSON(utils.ErrorResponse("Invalid case ID"))
	}

	userID := c.Locals("user_id").(uint)
	userRole := c.Locals("user_role").(string)

	err = h.caseService.ArchiveCase(uint(id), userID, userRole)
	if err != nil {
		return c.Status(400).JSON(utils.ErrorResponse(err.Error()))
	}

	return c.JSON(utils.SuccessResponse("Case archived successfully", nil))
}
