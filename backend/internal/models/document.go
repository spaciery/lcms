package models

import "time"

type Document struct {
	ID          uint      `json:"id" gorm:"primaryKey"`
	CaseID      uint      `json:"case_id" gorm:"not null"`
	Case        Case      `json:"case" gorm:"foreignKey:CaseID"`
	FileName    string    `json:"file_name" gorm:"not null"`
	FileSize    int64     `json:"file_size"`
	MimeType    string    `json:"mime_type"`
	StoragePath string    `json:"storage_path" gorm:"not null"`
	UploadedBy  uint      `json:"uploaded_by"`
	Uploader    User      `json:"uploader" gorm:"foreignKey:UploadedBy"`
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`
}

type NotificationRequest struct {
	Recipients []string `json:"recipients" validate:"required"`
	Subject    string   `json:"subject" validate:"required"`
	Message    string   `json:"message" validate:"required"`
}
