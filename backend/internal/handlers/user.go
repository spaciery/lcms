package handlers

import (
	"strconv"

	"github.com/gofiber/fiber/v2"
	"github.com/spaciery/lcms/internal/services"
	"github.com/spaciery/lcms/internal/utils"
)

type UserHandler struct {
	userService *services.UserService
}

func NewUserHandler(userService *services.UserService) *UserHandler {
	return &UserHandler{userService: userService}
}

func (h *UserHandler) GetUsers(c *fiber.Ctx) error {
	page, _ := strconv.Atoi(c.Query("page", "1"))
	limit, _ := strconv.Atoi(c.Query("limit", "10"))
	role := c.Query("role")

	users, total, err := h.userService.GetUsers(page, limit, role)
	if err != nil {
		return c.Status(500).JSON(utils.ErrorResponse("Failed to retrieve users"))
	}

	return c.JSON(utils.SuccessResponse("Users retrieved successfully", map[string]interface{}{
		"users": users,
		"total": total,
		"page":  page,
		"limit": limit,
	}))
}

func (h *UserHandler) GetUser(c *fiber.Ctx) error {
	id, err := strconv.Atoi(c.Params("id"))
	if err != nil {
		return c.Status(400).JSON(utils.ErrorResponse("Invalid user ID"))
	}

	user, err := h.userService.GetUserByID(uint(id))
	if err != nil {
		return c.Status(404).JSON(utils.ErrorResponse("User not found"))
	}

	return c.JSON(utils.SuccessResponse("User retrieved successfully", user))
}
