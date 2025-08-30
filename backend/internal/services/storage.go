package services

import (
	"context"
	"io"
	"log"
	"time"

	"github.com/minio/minio-go/v7"
	"github.com/spaciery/lcms/internal/config"
)

type StorageService struct {
	client *minio.Client
	config *config.Config
}

func NewStorageService(client *minio.Client, config *config.Config) *StorageService {
	return &StorageService{
		client: client,
		config: config,
	}
}

func (s *StorageService) InitializeBucket() error {
	ctx := context.Background()
	exists, err := s.client.BucketExists(ctx, s.config.Minio.Bucket)
	if err != nil {
		return err
	}

	if !exists {
		err = s.client.MakeBucket(ctx, s.config.Minio.Bucket, minio.MakeBucketOptions{})
		if err != nil {
			return err
		}
		log.Printf("Bucket %s created successfully", s.config.Minio.Bucket)
	}

	return nil
}

func (s *StorageService) UploadFile(objectPath string, reader io.Reader, size int64, contentType string) error {
	_, err := s.client.PutObject(
		context.Background(),
		s.config.Minio.Bucket,
		objectPath,
		reader,
		size,
		minio.PutObjectOptions{ContentType: contentType},
	)
	return err
}

func (s *StorageService) GetFileURL(ctx context.Context, objectPath string) (string, error) {
	url, err := s.client.PresignedGetObject(
		ctx,
		s.config.Minio.Bucket,
		objectPath,
		24*time.Hour,
		nil,
	)
	if err != nil {
		return "", err
	}
	return url.String(), nil
}

func (s *StorageService) DeleteFile(objectPath string) error {
	return s.client.RemoveObject(
		context.Background(),
		s.config.Minio.Bucket,
		objectPath,
		minio.RemoveObjectOptions{},
	)
}
