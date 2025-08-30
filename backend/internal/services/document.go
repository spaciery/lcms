package services

import (
	"errors"
	"fmt"
	"mime/multipart"
	"time"

	"github.com/spaciery/lcms/internal/models"
	"gorm.io/gorm"
)

type DocumentService struct {
	db      *gorm.DB
	storage *StorageService
	search  *SearchService
}

func NewDocumentService(db *gorm.DB, storage *StorageService, search *SearchService) *DocumentService {
	return &DocumentService{
		db:      db,
		storage: storage,
		search:  search,
	}
}

func (s *DocumentService) UploadDocument(caseID uint, file *multipart.FileHeader, userID uint) (*models.Document, error) {
	// Verify case exists and user has access
	var caseItem models.Case
	if err := s.db.Where("id = ? AND (lawyer_id = ? OR client_id = ?)", caseID, userID, userID).First(&caseItem).Error; err != nil {
		return nil, errors.New("case not found or access denied")
	}

	// Open file
	src, err := file.Open()
	if err != nil {
		return nil, errors.New("failed to open file")
	}
	defer src.Close()

	// Generate unique filename
	fileName := fmt.Sprintf("case-%d-%d-%s", caseID, time.Now().Unix(), file.Filename)
	objectPath := fmt.Sprintf("cases/%d/%s", caseID, fileName)

	// Upload to storage
	if err := s.storage.UploadFile(objectPath, src, file.Size, file.Header.Get("Content-Type")); err != nil {
		return nil, errors.New("failed to upload file")
	}

	// Save document record
	document := models.Document{
		CaseID:      caseID,
		FileName:    file.Filename,
		FileSize:    file.Size,
		MimeType:    file.Header.Get("Content-Type"),
		StoragePath: objectPath,
		UploadedBy:  userID,
	}

	if err := s.db.Create(&document).Error; err != nil {
		return nil, errors.New("failed to save document record")
	}

	// Load relationships
	s.db.Preload("Uploader").Preload("Case").First(&document, document.ID)

	// Index in search
	// s.search.IndexDocument(document)

	return &document, nil
}

func (s *DocumentService) GetCaseDocuments(caseID uint, userID uint) ([]models.Document, error) {
	// Verify case access
	var caseItem models.Case
	if err := s.db.Where("id = ? AND (lawyer_id = ? OR client_id = ?)", caseID, userID, userID).First(&caseItem).Error; err != nil {
		return nil, errors.New("case not found or access denied")
	}

	var documents []models.Document
	err := s.db.Where("case_id = ?", caseID).Preload("Uploader").Find(&documents).Error
	return documents, err
}

func (s *DocumentService) GetDocumentURL(documentID uint, userID uint) (string, error) {
	var document models.Document
	if err := s.db.Preload("Case").First(&document, documentID).Error; err != nil {
		return "", errors.New("document not found")
	}

	// Check access
	if document.Case.LawyerID != userID && document.Case.ClientID != userID {
		return "", errors.New("access denied")
	}

	return s.storage.GetFileURL(nil, document.StoragePath)
}
