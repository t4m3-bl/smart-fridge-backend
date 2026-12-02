// Package s3 wraps an S3-compatible object store (AWS S3, MinIO)
// using AWS SDK for Go v2. It issues presigned URLs for upload/download,
// checks object existence, and deletes objects.
package s3

import (
	"context"
	"errors"
	"fmt"
	"smart-fridge-backend/internal/config"
	"smart-fridge-backend/internal/dto"
	"strings"
	"time"

	"github.com/aws/aws-sdk-go-v2/aws"
	v4 "github.com/aws/aws-sdk-go-v2/aws/signer/v4"
	awscfg "github.com/aws/aws-sdk-go-v2/config"
	"github.com/aws/aws-sdk-go-v2/credentials"
	"github.com/aws/aws-sdk-go-v2/service/s3"
	"github.com/aws/aws-sdk-go-v2/service/s3/types"
)

type Repository struct {
	client        *s3.Client
	presignClient *s3.PresignClient
	bucket        string

	uploadTTL   time.Duration
	downloadTTL time.Duration
	deleteTTL   time.Duration
}

func New(ctx context.Context, cfg config.S3Storage) (*Repository, error) {
	awsCfg, err := awscfg.LoadDefaultConfig(
		ctx,
		awscfg.WithRegion(cfg.Region),
		awscfg.WithCredentialsProvider(credentials.NewStaticCredentialsProvider(
			cfg.AccessKeyID,
			cfg.SecretAccessKey,
			"",
		)),
	)
	if err != nil {
		return nil, fmt.Errorf("load storage configuration: %w", err)
	}

	client := s3.NewFromConfig(awsCfg, func(o *s3.Options) {
		o.BaseEndpoint = aws.String(cfg.Endpoint)
		o.UsePathStyle = true
		o.RequestChecksumCalculation = aws.RequestChecksumCalculationWhenRequired
	})

	return &Repository{
		client:        client,
		presignClient: s3.NewPresignClient(client),
		bucket:        cfg.Bucket,
		uploadTTL:     cfg.UploadTTL,
		downloadTTL:   cfg.DownloadTTL,
		deleteTTL:     cfg.DeleteTTL,
	}, nil
}

// PresignPut returns a presigned PUT URL for key with the given contentType.
// The returned headers must be sent verbatim by the client (Content-Type
// is part of the signature). URL lifetime is uploadTTL.
func (s *Repository) PresignPut(ctx context.Context, key, contentType string) (dto.ImageUploadResult, error) {
	request, err := s.presignClient.PresignPutObject(ctx, &s3.PutObjectInput{
		Bucket:      aws.String(s.bucket),
		Key:         aws.String(key),
		ContentType: aws.String(contentType),
	},
		s3.WithPresignExpires(s.uploadTTL),
	)
	if err != nil {
		return dto.ImageUploadResult{}, fmt.Errorf("presign image upload: %w", err)
	}

	return dto.ImageUploadResult{
		URL:       request.URL,
		Headers:   s.getHeaders(request),
		ExpiresAt: time.Now().Add(s.uploadTTL),
	}, nil
}

// PresignGet returns a presigned GET URL for key.
// URL lifetime is downloadTTL.
func (s *Repository) PresignGet(ctx context.Context, key string) (string, error) {
	request, err := s.presignClient.PresignGetObject(ctx, &s3.GetObjectInput{
		Bucket: aws.String(s.bucket),
		Key:    aws.String(key),
	},
		s3.WithPresignExpires(s.downloadTTL),
	)
	if err != nil {
		return "", fmt.Errorf("presign image download: %w", err)
	}

	return request.URL, nil
}

// ObjectExists reports whether key exists, using HeadObject.
// Returns (false, nil) on NotFound; other errors (e.g. 403) are wrapped.
func (s *Repository) ObjectExists(ctx context.Context, key string) (bool, error) {
	_, err := s.client.HeadObject(ctx, &s3.HeadObjectInput{
		Bucket: aws.String(s.bucket),
		Key:    aws.String(key),
	})
	if err != nil {
		if _, ok := errors.AsType[*types.NotFound](err); ok {
			return false, nil
		}
		return false, fmt.Errorf("head object %s: %w", key, err)
	}

	return true, nil
}

// Delete removes key. Runs in a detached context with deleteTTL
// so deletion completes even if the caller's ctx is canceled.
func (s *Repository) Delete(ctx context.Context, key string) error {
	ctx, cancel := context.WithTimeout(context.WithoutCancel(ctx), s.deleteTTL)
	defer cancel()

	_, err := s.client.DeleteObject(ctx, &s3.DeleteObjectInput{
		Bucket: aws.String(s.bucket),
		Key:    aws.String(key),
	})
	if err != nil {
		return fmt.Errorf("delete image %s: %w", key, err)
	}

	return nil
}

// getHeaders extracts signed headers into a map, skipping Host and empty values.
func (s *Repository) getHeaders(request *v4.PresignedHTTPRequest) map[string]string {
	headers := make(map[string]string, len(request.SignedHeader))
	for name, values := range request.SignedHeader {
		if strings.EqualFold(name, "host") || len(values) == 0 {
			continue
		}

		headers[name] = strings.Join(values, ",")
	}

	return headers
}
