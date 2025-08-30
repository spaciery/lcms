package routes

import (
	"github.com/gofiber/fiber/v2"
	"github.com/spaciery/lcms/internal/handlers"
	"github.com/spaciery/lcms/internal/middleware"
	"github.com/spaciery/lcms/internal/services"
)

func Setup(app *fiber.App, container *services.Container) {
	// Initialize handlers
	authHandler := handlers.NewAuthHandler(container.Auth)
	userHandler := handlers.NewUserHandler(container.User)
	caseHandler := handlers.NewCaseHandler(container.Case)
	documentHandler := handlers.NewDocumentHandler(container.Document)
	searchHandler := handlers.NewSearchHandler(container.Search)
	notificationHandler := handlers.NewNotificationHandler(container.Email, container.Case)

	// API group
	api := app.Group("/api/v1")

	// Auth routes (public)
	auth := api.Group("/auth")
	auth.Post("/register", authHandler.Register)
	auth.Post("/login", authHandler.Login)
	auth.Post("/logout", authHandler.Logout)
	auth.Get("/me", middleware.AuthMiddleware(container.Auth), authHandler.GetMe)

	// Protected routes
	protected := api.Group("", middleware.AuthMiddleware(container.Auth))

	// User routes
	users := protected.Group("/users")
	users.Get("/", middleware.AdminOnly, userHandler.GetUsers)
	users.Get("/:id", userHandler.GetUser)

	// Case routes
	cases := protected.Group("/cases")
	cases.Post("/", caseHandler.CreateCase)
	cases.Get("/", caseHandler.GetCases)
	cases.Get("/:id", caseHandler.GetCase)
	cases.Put("/:id", caseHandler.UpdateCase)
	cases.Delete("/:id", caseHandler.DeleteCase)

	// Document routes
	cases.Post("/:id/documents", documentHandler.UploadDocument)
	cases.Get("/:id/documents", documentHandler.GetCaseDocuments)
	protected.Get("/documents/:documentId/url", documentHandler.GetDocumentURL)

	// Notification routes
	cases.Post("/:id/notify", notificationHandler.SendNotification)

	// Search routes
	protected.Get("/search", searchHandler.Search)
}
