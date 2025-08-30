package models

import "time"

type Case struct {
	ID          uint       `json:"id" gorm:"primaryKey"`
	Title       string     `json:"title" gorm:"not null"`
	Description string     `json:"description"`
	Status      string     `json:"status" gorm:"default:'open'"`     // open, closed, pending, archived
	Priority    string     `json:"priority" gorm:"default:'medium'"` // low, medium, high, urgent
	LawyerID    uint       `json:"lawyer_id"`
	Lawyer      User       `json:"lawyer" gorm:"foreignKey:LawyerID"`
	ClientID    uint       `json:"client_id"`
	Client      User       `json:"client" gorm:"foreignKey:ClientID"`
	Documents   []Document `json:"documents"`
	CreatedAt   time.Time  `json:"created_at"`
	UpdatedAt   time.Time  `json:"updated_at"`
}

type CreateCaseRequest struct {
	Title       string `json:"title" validate:"required"`
	Description string `json:"description"`
	Priority    string `json:"priority" validate:"oneof=low medium high urgent"`
	ClientID    uint   `json:"client_id" validate:"required"`
}

type UpdateCaseRequest struct {
	Title       *string `json:"title,omitempty"`
	Description *string `json:"description,omitempty"`
	Status      *string `json:"status,omitempty" validate:"omitempty,oneof=open closed pending archived"`
	Priority    *string `json:"priority,omitempty" validate:"omitempty,oneof=low medium high urgent"`
}
