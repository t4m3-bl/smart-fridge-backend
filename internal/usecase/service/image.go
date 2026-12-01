package service

import (
	"context"
	"fmt"
	"smart-fridge-backend/internal/domain"
	"smart-fridge-backend/internal/dto"

	"github.com/google/uuid"
)

type ImageStorage interface {
	PresignPut(ctx context.Context, key, contentType string) (dto.ImageUploadResult, error)
	PresignGet(ctx context.Context, key string) (string, error)
	ObjectExists(ctx context.Context, key string) (bool, error)
	Delete(ctx context.Context, key string) error
}

type ProductImageService struct {
	storage    ImageStorage
	recognizer ProductRecognizer
}

func NewProductImageService(
	storage ImageStorage,
	recognizer ProductRecognizer,
) *ProductImageService {
	return &ProductImageService{
		storage:    storage,
		recognizer: recognizer,
	}
}

// PrepareUploads creates presigned PUT URLs for product images.
// It does not create or update products.
func (s *ProductImageService) PrepareUploads(ctx context.Context, userID domain.UserID, inputs []dto.ImageUploadInput) ([]dto.ImageUploadTarget, error) {
	prefix := fmt.Sprintf("products/%s/images/", uuid.UUID(userID))
	return s.prepareUploads(ctx, userID, inputs, prefix)
}

func (s *ProductImageService) prepareUploads(
	ctx context.Context,
	userID domain.UserID,
	inputs []dto.ImageUploadInput,
	prefix string,
) ([]dto.ImageUploadTarget, error) {
	targets := make([]dto.ImageUploadTarget, 0, len(inputs))

	for _, input := range inputs {
		objectID := makeUploadObjectID(userID, input.OperationID)
		key := imageUploadKey(prefix, input.OperationID, objectID)

		res, err := s.storage.PresignPut(
			ctx,
			key,
			input.ContentType,
		)
		if err != nil {
			return nil, fmt.Errorf("presign image upload: %w", err)
		}

		targets = append(targets, dto.ImageUploadTarget{
			OperationID:     input.OperationID,
			ObjectID:        objectID.String(),
			ImageKey:        key,
			UploadURL:       res.URL,
			ExpiresAt:       res.ExpiresAt,
			RequiredHeaders: res.Headers,
		})
	}

	return targets, nil
}

func imageUploadKey(prefix string, operationID, objectID uuid.UUID) string {
	return fmt.Sprintf("%s%s/%s", prefix, operationID, objectID)
}

func makeUploadObjectID(userID domain.UserID, operationID uuid.UUID) uuid.UUID {
	return uuid.NewSHA1(
		uuid.UUID(userID),
		[]byte(operationID.String()),
	)
}
