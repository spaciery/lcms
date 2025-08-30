package services

import (
	"errors"

	"github.com/spaciery/lcms/internal/models"
	"gorm.io/gorm"
)

type CaseService struct {
	db     *gorm.DB
	search *SearchService
}

func NewCaseService(db *gorm.DB, search *SearchService) *CaseService {
	return &CaseService{
		db:     db,
		search: search,
	}
}

func (s *CaseService) CreateCase(req *models.CreateCaseRequest, lawyerID uint) (*models.Case, error) {
	// Verify client exists
	var client models.User
	if err := s.db.Where("id = ? AND role = 'client'", req.ClientID).First(&client).Error; err != nil {
		return nil, errors.New("invalid client ID")
	}

	// Create case
	newCase := models.Case{
		Title:       req.Title,
		Description: req.Description,
		Priority:    req.Priority,
		LawyerID:    lawyerID,
		ClientID:    req.ClientID,
		Status:      "open",
	}

	if err := s.db.Create(&newCase).Error; err != nil {
		return nil, errors.New("failed to create case")
	}

	// Load relationships
	s.db.Preload("Lawyer").Preload("Client").First(&newCase, newCase.ID)

	// Index in search
	// s.search.IndexCase(newCase)

	return &newCase, nil
}

func (s *CaseService) GetCases(userID uint, userRole string, page, limit int, filters map[string]string) ([]models.Case, int64, error) {
	var cases []models.Case
	var total int64

	query := s.db.Preload("Lawyer").Preload("Client").Preload("Documents")

	// Filter based on user role
	switch userRole {
	case "client":
		query = query.Where("client_id = ?", userID)
	case "lawyer", "staff":
		query = query.Where("lawyer_id = ?", userID)
	case "admin":
		// Admin can see all cases
	}

	// Additional filters
	if status := filters["status"]; status != "" {
		query = query.Where("status = ?", status)
	}
	if lawyerID := filters["lawyer_id"]; lawyerID != "" {
		query = query.Where("lawyer_id = ?", lawyerID)
	}
	if clientID := filters["client_id"]; clientID != "" {
		query = query.Where("client_id = ?", clientID)
	}

	query.Model(&models.Case{}).Count(&total)

	offset := (page - 1) * limit
	err := query.Offset(offset).Limit(limit).Order("created_at DESC").Find(&cases).Error

	return cases, total, err
}

func (s *CaseService) GetCaseByID(id uint, userID uint, userRole string) (*models.Case, error) {
	var caseItem models.Case
	query := s.db.Preload("Lawyer").Preload("Client").Preload("Documents.Uploader")

	// Filter based on user role
	switch userRole {
	case "client":
		query = query.Where("client_id = ?", userID)
	case "lawyer", "staff":
		query = query.Where("lawyer_id = ?", userID)
	case "admin":
		// Admin can see all cases
	}

	if err := query.First(&caseItem, id).Error; err != nil {
		return nil, errors.New("case not found")
	}

	return &caseItem, nil
}

func (s *CaseService) UpdateCase(id uint, req *models.UpdateCaseRequest, userID uint, userRole string) (*models.Case, error) {
	var caseItem models.Case
	query := s.db

	// Filter based on user role
	switch userRole {
	case "client":
		query = query.Where("client_id = ?", userID)
	case "lawyer", "staff":
		query = query.Where("lawyer_id = ?", userID)
	case "admin":
		// Admin can update all cases
	}

	if err := query.First(&caseItem, id).Error; err != nil {
		return nil, errors.New("case not found")
	}

	// Update fields
	updates := make(map[string]interface{})
	if req.Title != nil {
		updates["title"] = *req.Title
	}
	if req.Description != nil {
		updates["description"] = *req.Description
	}
	if req.Status != nil {
		updates["status"] = *req.Status
	}
	if req.Priority != nil {
		updates["priority"] = *req.Priority
	}

	if err := s.db.Model(&caseItem).Updates(updates).Error; err != nil {
		return nil, errors.New("failed to update case")
	}

	// Reload with relationships
	s.db.Preload("Lawyer").Preload("Client").First(&caseItem, id)

	// Update in search
	// s.search.IndexCase(caseItem)

	return &caseItem, nil
}

func (s *CaseService) ArchiveCase(id uint, userID uint, userRole string) error {
	var caseItem models.Case
	query := s.db

	// Only lawyers and admins can archive cases
	if userRole == "client" {
		return errors.New("insufficient permissions")
	}

	switch userRole {
	case "lawyer", "staff":
		query = query.Where("lawyer_id = ?", userID)
	case "admin":
		// Admin can archive all cases
	}

	if err := query.First(&caseItem, id).Error; err != nil {
		return errors.New("case not found")
	}

	return s.db.Model(&caseItem).Update("status", "archived").Error
}
