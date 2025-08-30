package handlers

import (
	"strconv"

	"github.com/gofiber/fiber/v2"
	"github.com/spaciery/lcms/internal/services"
	"github.com/spaciery/lcms/internal/utils"
)

type DocumentHandler struct {
	documentService *services.DocumentService
}

func NewDocumentHandler(documentService *services.DocumentService) *DocumentHandler {
	return &DocumentHandler{documentService: documentService}
}

func (h *DocumentHandler) UploadDocument(c *fiber.Ctx) error {
	caseID, err := strconv.Atoi(c.Params("id"))
	if err != nil {
		return c.Status(400).JSON(utils.ErrorResponse("Invalid case ID"))
	}

	userID := c.Locals("user_id").(uint)

	file, err := c.FormFile("file")
	if err != nil {
		return c.Status(400).JSON(utils.ErrorResponse("No file uploaded"))
	}

	document, err := h.documentService.UploadDocument(uint(caseID), file, userID)
	if err != nil {
		return c.Status(400).JSON(utils.ErrorResponse(err.Error()))
	}

	return c.Status(201).JSON(utils.SuccessResponse("Document uploaded successfully", document))
}

func (h *DocumentHandler) GetCaseDocuments(c *fiber.Ctx) error {
	caseID, err := strconv.Atoi(c.Params("id"))
	if err != nil {
		return c.Status(400).JSON(utils.ErrorResponse("Invalid case ID"))
	}

	userID := c.Locals("user_id").(uint)

	documents, err := h.documentService.GetCaseDocuments(uint(caseID), userID)
	if err != nil {
		return c.Status(400).JSON(utils.ErrorResponse(err.Error()))
	}

	return c.JSON(utils.SuccessResponse("Documents retrieved successfully", documents))
}

func (h *DocumentHandler) GetDocumentURL(c *fiber.Ctx) error {
	documentID, err := strconv.Atoi(c.Params("documentId"))
	if err != nil {
		return c.Status(400).JSON(utils.ErrorResponse("Invalid document ID"))
	}

	userID := c.Locals("user_id").(uint)

	url, err := h.documentService.GetDocumentURL(uint(documentID), userID)
	if err != nil {
		return c.Status(400).JSON(utils.ErrorResponse(err.Error()))
	}

	return c.JSON(utils.SuccessResponse("Document URL generated successfully", map[string]string{
		"url": url,
	}))
}
