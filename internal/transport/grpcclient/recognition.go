package grpcclient

import (
	"context"
	"crypto/tls"
	"fmt"
	"smart-fridge-backend/internal/config"
	"smart-fridge-backend/internal/domain"
	"smart-fridge-backend/internal/dto"
	"smart-fridge-backend/internal/transport/grpcclient/mlpb"
	"time"

	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/credentials"
	"google.golang.org/grpc/credentials/insecure"
	"google.golang.org/grpc/status"
)

type RecognitionClient struct {
	conn    *grpc.ClientConn
	timeout time.Duration
}

func NewRecognitionClient(cfg config.ML, options ...grpc.DialOption) (*RecognitionClient, error) {
	if cfg.Address == "" {
		return &RecognitionClient{}, nil
	}

	creds := credentials.NewTLS(&tls.Config{MinVersion: tls.VersionTLS12})
	if cfg.Insecure {
		creds = insecure.NewCredentials()
	}

	options = append([]grpc.DialOption{grpc.WithTransportCredentials(creds)}, options...)
	conn, err := grpc.NewClient(cfg.Address, options...)
	if err != nil {
		return nil, fmt.Errorf("create recognition client: %w", err)
	}

	return &RecognitionClient{conn: conn, timeout: cfg.Timeout}, nil
}

func (c *RecognitionClient) Close() error {
	if c.conn == nil {
		return nil
	}

	return c.conn.Close()
}

func (c *RecognitionClient) Recognize(ctx context.Context, imageKeys []string) (dto.ProductRecognition, error) {
	if c.conn == nil {
		return dto.ProductRecognition{}, domain.ErrRecognitionUnavailable
	}

	ctx, cancel := context.WithTimeout(ctx, c.timeout)
	defer cancel()

	client := mlpb.NewProductRecognitionServiceClient(c.conn)
	result, err := client.RecognizeProduct(ctx, &mlpb.RecognizeProductRequest{ImageKeys: imageKeys})
	if err != nil {
		return dto.ProductRecognition{}, recognitionError(err)
	}

	return dto.ProductRecognition{
		Name:           result.GetName(),
		Category:       result.GetCategory(),
		ProductionDate: result.GetProductionDate(),
		ExpiryDate:     result.GetExpiryDate(),
	}, nil
}

func recognitionError(err error) error {
	code := status.Code(err)
	if code == codes.NotFound {
		return domain.ErrNotFound
	}

	if code == codes.Unavailable {
		return fmt.Errorf("%w: %w", domain.ErrRecognitionUnavailable, err)
	}

	if code == codes.DeadlineExceeded {
		return fmt.Errorf("%w: %w", domain.ErrRecognitionTimeout, err)
	}

	return fmt.Errorf("%w: %w", domain.ErrRecognitionFailed, err)
}
