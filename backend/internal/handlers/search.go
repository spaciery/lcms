package handlers

import (
	"strconv"

	"github.com/gofiber/fiber/v2"
	"github.com/spaciery/lcms/internal/services"
	"github.com/spaciery/lcms/internal/utils"
)

type SearchHandler struct {
	searchService *services.SearchService
}

func NewSearchHandler(searchService *services.SearchService) *SearchHandler {
	return &SearchHandler{searchService: searchService}
}

func (h *SearchHandler) Search(c *fiber.Ctx) error {
	query := c.Query("q")
	if query == "" {
		return c.Status(400).JSON(utils.ErrorResponse("Search query is required"))
	}

	searchType := c.Query("type", "all") // all, cases, documents
	limitStr := c.Query("limit", "10")
	limit, _ := strconv.ParseInt(limitStr, 10, 64)

	if limit <= 0 {
		limit = 10
	}
	if limit > 100 {
		limit = 100
	}

	results, err := h.searchService.Search(query, searchType, limit)
	if err != nil {
		return c.Status(500).JSON(utils.ErrorResponse("Search failed"))
	}

	return c.JSON(utils.SuccessResponse("Search completed successfully", results))
}
