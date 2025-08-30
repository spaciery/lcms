package handlers

import (
	"time"

	"github.com/gofiber/fiber/v2"
	"github.com/spaciery/lcms/internal/models"
	"github.com/spaciery/lcms/internal/services"
	"github.com/spaciery/lcms/internal/utils"
)

type AuthHandler struct {
	authService *services.AuthService
}

func NewAuthHandler(authService *services.AuthService) *AuthHandler {
	return &AuthHandler{authService: authService}
}

func (h *AuthHandler) Register(c *fiber.Ctx) error {
	var req models.RegisterRequest
	if err := c.BodyParser(&req); err != nil {
		return c.Status(400).JSON(utils.ErrorResponse("Invalid request body"))
	}

	user, err := h.authService.Register(&req)
	if err != nil {
		return c.Status(400).JSON(utils.ErrorResponse(err.Error()))
	}

	return c.Status(201).JSON(utils.SuccessResponse("User created successfully", user))
}

func (h *AuthHandler) Login(c *fiber.Ctx) error {
	var req models.LoginRequest
	if err := c.BodyParser(&req); err != nil {
		return c.Status(400).JSON(utils.ErrorResponse("Invalid request body"))
	}

	user, token, err := h.authService.Login(&req)
	if err != nil {
		return c.Status(401).JSON(utils.ErrorResponse(err.Error()))
	}

	// TODO: production settings
	// Set token as cookie (HTTPS prod)
	// c.Cookie(&fiber.Cookie{
	// 	Name:     "token",
	// 	Value:    token,
	// 	Expires:  time.Now().Add(24 * time.Hour), // 1-day expiry
	// 	HTTPOnly: true,                           // prevents JS access
	// 	Secure:   true,                           // use HTTPS in production
	// 	SameSite: "Strict",                       // adjust if frontend on different domain
	// 	Path:     "/",
	// })

	c.ClearCookie("token")

	c.Cookie(&fiber.Cookie{
		Name:     "token",
		Value:    token,
		Expires:  time.Now().Add(24 * time.Hour),
		HTTPOnly: true,
		Secure:   false, // disable for local dev
		SameSite: "Lax", // allows navigation from frontend
		Path:     "/",
	})

	return c.JSON(utils.SuccessResponse("Login successful", map[string]interface{}{
		"user": user,
	}))
}

func (h *AuthHandler) Logout(c *fiber.Ctx) error {
	// TODO: production settings
	// Expire the cookie
	c.Cookie(&fiber.Cookie{
		Name:     "token",
		Value:    "",
		Expires:  time.Now().Add(-time.Hour), // set past expiry
		HTTPOnly: true,
		Secure:   false, // true if https
		SameSite: "Lax",
		Path:     "/",
	})
	return c.JSON(utils.SuccessResponse("Logout successful", nil))
}

func (h *AuthHandler) GetMe(c *fiber.Ctx) error {

	userID := c.Locals("user_id").(uint)

	user, err := h.authService.GetUserByID(userID)
	if err != nil {
		return c.Status(404).JSON(utils.ErrorResponse("User not found"))
	}

	return c.JSON(utils.SuccessResponse("User retrieved successfully", user))
}
