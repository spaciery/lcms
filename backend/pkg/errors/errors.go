package errors

import "fmt"

// Custom error types
type ValidationError struct {
	Field   string `json:"field"`
	Message string `json:"message"`
}

func (e ValidationError) Error() string {
	return fmt.Sprintf("validation error on field %s: %s", e.Field, e.Message)
}

type NotFoundError struct {
	Resource string      `json:"resource"`
	ID       interface{} `json:"id"`
}

func (e NotFoundError) Error() string {
	return fmt.Sprintf("%s with ID %v not found", e.Resource, e.ID)
}

type UnauthorizedError struct {
	Message string `json:"message"`
}

func (e UnauthorizedError) Error() string {
	return e.Message
}

type ForbiddenError struct {
	Message string `json:"message"`
}

func (e ForbiddenError) Error() string {
	return e.Message
}

type InternalError struct {
	Message string `json:"message"`
}

func (e InternalError) Error() string {
	return e.Message
}
