package controllers

import (
	"context"
	"smart-fridge-backend/internal/domain"
	"smart-fridge-backend/internal/dto"
	"smart-fridge-backend/internal/transport/http/api"
	"smart-fridge-backend/internal/transport/http/middleware"
	"smart-fridge-backend/internal/usecase/service"
)

type ImageController struct {
	service *service.ProductImageService
}

func NewImageController(s *service.ProductImageService) *ImageController {
	return &ImageController{
		service: s,
	}
}

func (c *ImageController) PrepareProductImageUploads(
	ctx context.Context,
	request api.PrepareProductImageUploadsRequestObject,
) (api.PrepareProductImageUploadsResponseObject, error) {
	userID, err := middleware.GetUserID(ctx)
	if err != nil {
		return nil, err
	}

	inputs, err := imageUploadInputs(request.Body.Operations)
	if err != nil {
		return nil, err
	}

	uploads, err := c.service.PrepareUploads(ctx, domain.UserID(userID), inputs)
	if err != nil {
		return nil, err
	}

	return api.PrepareProductImageUploads200JSONResponse{
		Uploads: imageUploadTargets(uploads),
	}, nil
}

func (c *ImageController) PrepareRecognitionImageUploads(
	ctx context.Context,
	request api.PrepareRecognitionImageUploadsRequestObject,
) (api.PrepareRecognitionImageUploadsResponseObject, error) {
	userID, err := middleware.GetUserID(ctx)
	if err != nil {
		return nil, err
	}

	inputs, err := imageUploadInputs(request.Body.Operations)
	if err != nil {
		return nil, err
	}

	uploads, err := c.service.PrepareRecognitionUploads(ctx, domain.UserID(userID), inputs)
	if err != nil {
		return nil, err
	}

	return api.PrepareRecognitionImageUploads200JSONResponse{
		Uploads: imageUploadTargets(uploads),
	}, nil
}

func (c *ImageController) RecognizeProduct(
	ctx context.Context,
	request api.RecognizeProductRequestObject,
) (api.RecognizeProductResponseObject, error) {
	userID, err := middleware.GetUserID(ctx)
	if err != nil {
		return nil, err
	}

	result, err := c.service.Recognize(ctx, domain.UserID(userID), request.Body.ImageKeys)
	if err != nil {
		return nil, err
	}

	return api.RecognizeProduct200JSONResponse{
		Name:           result.Name,
		Category:       result.Category,
		ProductionDate: result.ProductionDate,
		ExpiryDate:     result.ExpiryDate,
	}, nil
}

func imageUploadInputs(operations []api.ProductImageUpload) ([]dto.ImageUploadInput, error) {
	if len(operations) == 0 {
		return nil, domain.NewValidationErr("operations", "at least one operation is required")
	}

	inputs := make([]dto.ImageUploadInput, 0, len(operations))
	for _, operation := range operations {
		inputs = append(inputs, dto.ImageUploadInput{
			OperationID: operation.OperationId,
			ContentType: string(operation.ContentType),
		})
	}

	return inputs, nil
}

func imageUploadTargets(uploads []dto.ImageUploadTarget) []api.ProductImageUploadTarget {
	response := make([]api.ProductImageUploadTarget, 0, len(uploads))
	for _, upload := range uploads {
		response = append(response, api.ProductImageUploadTarget{
			OperationId:     upload.OperationID,
			UploadUrl:       upload.UploadURL,
			ObjectId:        upload.ObjectID,
			ImageKey:        upload.ImageKey,
			ExpiresAt:       upload.ExpiresAt,
			RequiredHeaders: upload.RequiredHeaders,
		})
	}

	return response
}
