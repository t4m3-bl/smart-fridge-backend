package http

import (
	"bytes"
	"context"
	"encoding/json"
	"net"
	"net/http"
	"net/http/httptest"
	"smart-fridge-backend/internal/config"
	"smart-fridge-backend/internal/domain"
	"smart-fridge-backend/internal/dto"
	"smart-fridge-backend/internal/transport/grpcclient"
	"smart-fridge-backend/internal/transport/grpcclient/mlpb"
	"smart-fridge-backend/internal/transport/http/api"
	"smart-fridge-backend/internal/transport/http/controllers"
	"smart-fridge-backend/internal/usecase/service"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/stretchr/testify/require"
	"google.golang.org/grpc"
	"google.golang.org/grpc/test/bufconn"
)

func TestRecognitionFlow(t *testing.T) {
	t.Parallel()

	ml := &recognitionTestML{requests: make(chan []string, 1)}
	grpcServer := grpc.NewServer()
	mlpb.RegisterProductRecognitionServiceServer(grpcServer, ml)
	listener := bufconn.Listen(1 << 20)
	t.Cleanup(grpcServer.Stop)
	go func() { _ = grpcServer.Serve(listener) }()

	client, err := grpcclient.NewRecognitionClient(config.ML{
		Address: "passthrough:///bufnet", Timeout: 5 * time.Second, Insecure: true,
	}, grpc.WithContextDialer(func(ctx context.Context, _ string) (net.Conn, error) {
		return listener.DialContext(ctx)
	}))
	require.NoError(t, err)
	t.Cleanup(func() { require.NoError(t, client.Close()) })

	storage := recognitionTestStorage{uploaded: make(map[string]bool)}
	images := service.NewProductImageService(storage, client)
	handler := &Handler{ImageController: controllers.NewImageController(images)}
	user := domain.UserID(uuid.New())
	auth, err := NewAuthenticator(recognitionTestVerifier{user: user})
	require.NoError(t, err)
	server, err := NewServer(&config.API{}, auth, handler)
	require.NoError(t, err)

	post := func(path string, body any) *httptest.ResponseRecorder {
		t.Helper()
		payload, err := json.Marshal(body)
		require.NoError(t, err)
		request := httptest.NewRequestWithContext(t.Context(), http.MethodPost, "/api/v1/recognition"+path, bytes.NewReader(payload))
		request.Header.Set("Authorization", "Bearer test-token")
		request.Header.Set("Content-Type", "application/json")
		response := httptest.NewRecorder()
		server.echo.ServeHTTP(response, request)
		return response
	}

	prepared := post("/images/batch", api.ProductImageBatchRequest{Operations: []api.ProductImageUpload{
		{OperationId: uuid.New(), ContentType: "image/jpeg"},
		{OperationId: uuid.New(), ContentType: "image/png"},
	}})
	require.Equal(t, http.StatusOK, prepared.Code, prepared.Body.String())
	var targets api.ProductImageBatchResponse
	require.NoError(t, json.Unmarshal(prepared.Body.Bytes(), &targets))
	require.Len(t, targets.Uploads, 2)
	first, second := targets.Uploads[0].ImageKey, targets.Uploads[1].ImageKey
	require.Contains(t, first, "recognition/"+uuid.UUID(user).String()+"/")
	require.Contains(t, second, "recognition/"+uuid.UUID(user).String()+"/")
	require.NotEqual(t, first, second)

	storage.uploaded[first] = true
	missing := post("/recognize", api.ProductRecognitionRequest{ImageKeys: []string{first, second}})
	require.Equal(t, http.StatusNotFound, missing.Code, missing.Body.String())
	foreignKey := "recognition/" + uuid.NewString() + "/photo"
	storage.uploaded[foreignKey] = true
	foreign := post("/recognize", api.ProductRecognitionRequest{ImageKeys: []string{first, foreignKey}})
	require.Equal(t, http.StatusNotFound, foreign.Code, foreign.Body.String())
	require.Empty(t, ml.requests)

	storage.uploaded[second] = true
	result := post("/recognize", api.ProductRecognitionRequest{ImageKeys: []string{second, first}})
	require.Equal(t, http.StatusOK, result.Code, result.Body.String())
	require.JSONEq(t, `{"name":"ребрышки свиные","category":"мясо","production_date":"05.11.2026","expiry_date":"10.12.2026"}`, result.Body.String())
	require.Len(t, ml.requests, 1)
	require.Equal(t, []string{second, first}, <-ml.requests)
}

type recognitionTestStorage struct {
	service.ImageStorage
	uploaded map[string]bool
}

func (s recognitionTestStorage) PresignPut(_ context.Context, key, contentType string) (dto.ImageUploadResult, error) {
	return dto.ImageUploadResult{
		URL:       "https://storage.example/" + key,
		Headers:   map[string]string{"Content-Type": contentType},
		ExpiresAt: time.Now().Add(15 * time.Minute),
	}, nil
}

func (s recognitionTestStorage) ObjectExists(_ context.Context, key string) (bool, error) {
	return s.uploaded[key], nil
}

type recognitionTestVerifier struct {
	user domain.UserID
}

func (v recognitionTestVerifier) Verify(_ string) (domain.UserID, error) {
	return v.user, nil
}

type recognitionTestML struct {
	mlpb.UnimplementedProductRecognitionServiceServer
	requests chan []string
}

func (s *recognitionTestML) RecognizeProduct(ctx context.Context, req *mlpb.RecognizeProductRequest) (*mlpb.RecognizeProductResponse, error) {
	select {
	case s.requests <- req.GetImageKeys():
	case <-ctx.Done():
		return nil, ctx.Err()
	}

	return &mlpb.RecognizeProductResponse{
		Name:           "ребрышки свиные",
		Category:       "мясо",
		ProductionDate: "05.11.2026",
		ExpiryDate:     "10.12.2026",
	}, nil
}
