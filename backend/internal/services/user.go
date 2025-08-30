package services

import (
	"errors"

	"github.com/spaciery/lcms/internal/models"
	"gorm.io/gorm"
)

type UserService struct {
	db *gorm.DB
}

func NewUserService(db *gorm.DB) *UserService {
	return &UserService{db: db}
}

func (s *UserService) GetUsers(page, limit int, role string) ([]models.User, int64, error) {
	var users []models.User
	var total int64

	query := s.db.Select("id, email, first_name, last_name, role, is_active, created_at, updated_at")

	if role != "" {
		query = query.Where("role = ?", role)
	}

	query.Model(&models.User{}).Count(&total)

	offset := (page - 1) * limit
	err := query.Offset(offset).Limit(limit).Find(&users).Error

	return users, total, err
}

func (s *UserService) GetUserByID(id uint) (*models.User, error) {
	var user models.User
	err := s.db.Select("id, email, first_name, last_name, role, is_active, created_at, updated_at").First(&user, id).Error
	if err != nil {
		return nil, errors.New("user not found")
	}
	return &user, nil
}

func (s *UserService) GetUsersByRole(role string) ([]models.User, error) {
	var users []models.User
	err := s.db.Where("role = ? AND is_active = ?", role, true).Find(&users).Error
	return users, err
}
