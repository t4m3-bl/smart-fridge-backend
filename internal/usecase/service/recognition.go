package service

import (
	"context"
	"fmt"
	"smart-fridge-backend/internal/domain"
	"smart-fridge-backend/internal/dto"
	"strings"

	"github.com/google/uuid"
)

type ProductRecognizer interface {
	Recognize(ctx context.Context, imageKeys []string) (dto.ProductRecognition, error)
}

func (s *ProductImageService) PrepareRecognitionUploads(
	ctx context.Context,
	userID domain.UserID,
	inputs []dto.ImageUploadInput,
) ([]dto.ImageUploadTarget, error) {
	operationIDs := make(map[uuid.UUID]struct{}, len(inputs))
	for _, input := range inputs {
		if _, exists := operationIDs[input.OperationID]; exists {
			return nil, domain.NewValidationErr("operations", "operationId values must be unique")
		}

		operationIDs[input.OperationID] = struct{}{}
	}

	targets, err := s.prepareUploads(ctx, userID, inputs, recognitionKeyPrefix(userID))
	if err != nil {
		return nil, fmt.Errorf("%w: %w", domain.ErrImageStorageFailed, err)
	}

	return targets, nil
}

func (s *ProductImageService) Recognize(
	ctx context.Context,
	userID domain.UserID,
	imageKeys []string,
) (dto.ProductRecognition, error) {
	prefix := recognitionKeyPrefix(userID)
	for _, key := range imageKeys {
		if !validRecognitionKey(userID, prefix, key) {
			return dto.ProductRecognition{}, domain.ErrNotFound
		}
	}

	for _, key := range imageKeys {
		exists, err := s.storage.ObjectExists(ctx, key)
		if err != nil {
			return dto.ProductRecognition{}, fmt.Errorf("%w: check recognition image: %w", domain.ErrImageStorageFailed, err)
		}

		if !exists {
			return dto.ProductRecognition{}, domain.ErrNotFound
		}
	}

	return s.recognizer.Recognize(ctx, imageKeys)
}

func recognitionKeyPrefix(userID domain.UserID) string {
	return fmt.Sprintf("recognition/%s/", uuid.UUID(userID))
}

func validRecognitionKey(userID domain.UserID, prefix, key string) bool {
	suffix, ok := strings.CutPrefix(key, prefix)
	if !ok {
		return false
	}

	operation, _, ok := strings.Cut(suffix, "/")
	if !ok {
		return false
	}

	operationID, err := uuid.Parse(operation)
	return err == nil && key == imageUploadKey(prefix, operationID, makeUploadObjectID(userID, operationID))
}
