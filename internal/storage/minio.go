package storage

import (
	"context"
	"errors"
	"fmt"
	"io"
	"os"

	"github.com/minio/minio-go/v7"
	"github.com/minio/minio-go/v7/pkg/credentials"
)

const MaxImageSize int64 = 10 * 1024 * 1024

type Storage struct {
	client *minio.Client
	bucket string
}

// Подключение к хранилищу
func Connect(ctx context.Context) (*Storage, error) {
	endpoint := os.Getenv("MINIO_ENDPOINT")
	user := os.Getenv("MINIO_ROOT_USER")
	password := os.Getenv("MINIO_ROOT_PASSWORD")
	bucket := os.Getenv("MINIO_BUCKET")

	if endpoint == "" || user == "" ||
		password == "" || bucket == "" {
		return nil, errors.New("Отсутствуют настройки MinIO")
	}

	client, err := minio.New(endpoint, &minio.Options{
		Creds:  credentials.NewStaticV4(user, password, ""),
		Secure: false,
	})

	if err != nil {
		return nil, fmt.Errorf("Ошибка MinIO: %w", err)
	}

	exists, err := client.BucketExists(ctx, bucket)
	if err != nil {
		return nil, fmt.Errorf("Ошибка проверки бакета: %w", err)
	}

	if !exists {
		err = client.MakeBucket(ctx, bucket, minio.MakeBucketOptions{})
		if err != nil {
			return nil, fmt.Errorf("Ошибка создания бакета: %w", err)
		}
	}

	return &Storage{
		client: client,
		bucket: bucket,
	}, nil
}

// Загрузка файла
func (s *Storage) Upload(
	ctx context.Context,
	key string,
	reader io.Reader,
	size int64,
	contentType string,
) error {

	if size < 1 || size > MaxImageSize {
		return errors.New("Некорректный размер файла")
	}

	_, err := s.client.PutObject(
		ctx,
		s.bucket,
		key,
		reader,
		size,
		minio.PutObjectOptions{
			ContentType: contentType,
		},
	)

	return err
}

// Получение файла
func (s *Storage) Open(
	ctx context.Context,
	key string,
) (*minio.Object, error) {

	return s.client.GetObject(
		ctx,
		s.bucket,
		key,
		minio.GetObjectOptions{},
	)
}

// Удаление файла
func (s *Storage) Delete(
	ctx context.Context,
	key string,
) error {

	return s.client.RemoveObject(
		ctx,
		s.bucket,
		key,
		minio.RemoveObjectOptions{},
	)
}

// Проверка хранилища
func (s *Storage) Ping(ctx context.Context) error {
	exists, err := s.client.BucketExists(ctx, s.bucket)

	if err != nil {
		return err
	}

	if !exists {
		return errors.New("Бакет не найден")
	}

	return nil
}
