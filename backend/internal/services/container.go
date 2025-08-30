package services

import (
	"log"

	"github.com/meilisearch/meilisearch-go"
	"github.com/minio/minio-go/v7"
	"github.com/minio/minio-go/v7/pkg/credentials"
	"github.com/spaciery/lcms/internal/config"
	"gorm.io/gorm"
)

type Container struct {
	DB       *gorm.DB
	Config   *config.Config
	Auth     *AuthService
	User     *UserService
	Case     *CaseService
	Document *DocumentService
	Search   *SearchService
	Email    *EmailService
	Storage  *StorageService
}

func NewContainer(db *gorm.DB, cfg *config.Config) (*Container, error) {
	// Initialize external clients
	minioClient, err := initMinioClient(cfg)
	if err != nil {
		return nil, err
	}

	searchClient := meilisearch.New("http://localhost:7700", meilisearch.WithAPIKey("foobar"))

	// Initialize services
	storageService := NewStorageService(minioClient, cfg)
	searchService := NewSearchService(searchClient)
	emailService := NewEmailService(cfg)
	authService := NewAuthService(db, cfg)
	userService := NewUserService(db)
	caseService := NewCaseService(db, searchService)
	documentService := NewDocumentService(db, storageService, searchService)

	// Setup storage and search
	if err := storageService.InitializeBucket(); err != nil {
		log.Printf("Warning: Failed to initialize storage bucket: %v", err)
	}

	if err := searchService.InitializeIndexes(); err != nil {
		log.Printf("Warning: Failed to initialize search indexes: %v", err)
	}

	return &Container{
		DB:       db,
		Config:   cfg,
		Auth:     authService,
		User:     userService,
		Case:     caseService,
		Document: documentService,
		Search:   searchService,
		Email:    emailService,
		Storage:  storageService,
	}, nil
}

func initMinioClient(cfg *config.Config) (*minio.Client, error) {
	return minio.New(cfg.Minio.Endpoint, &minio.Options{
		Creds:  credentials.NewStaticV4(cfg.Minio.AccessKey, cfg.Minio.SecretKey, ""),
		Secure: cfg.Minio.UseSSL,
	})
}
