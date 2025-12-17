package handlers

import (
	"bytes"
	"context"
	"encoding/json"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"os"
	"testing"
	"time"

	mock_handlers "effective-test/internal/api/handlers/mocks"
	"effective-test/internal/domain"

	"github.com/gin-gonic/gin"
	"github.com/golang/mock/gomock"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestHandlerCreateSubscription(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	mockService := mock_handlers.NewMockSubHandlersService(ctrl)
	logger := slog.New(slog.NewTextHandler(os.Stdout, nil)) // ✅ Правильный logger
	handler := NewHandler(mockService, logger)

	gin.SetMode(gin.TestMode)
	router := gin.New()
	router.POST("/api/v1/subscriptions", handler.CreateSubscription)

	req := CreateRequest{ // ✅ domain.
		ServiceName: "Netflix",
		Price:       599,
		UserID:      "60601fee-2bf1-4721-ae6f-7636e79a0cba",
		StartDate:   "07-2025",
	}

	body, _ := json.Marshal(req)
	httpReq, _ := http.NewRequest("POST", "/api/v1/subscriptions", bytes.NewReader(body))
	httpReq.Header.Set("Content-Type", "application/json")

	mockService.EXPECT().
		Create(gomock.Any(), gomock.Any()).
		DoAndReturn(func(ctx context.Context, s *domain.Subscription) error {
			s.ID = 1
			s.CreatedAt = time.Now()
			s.UpdatedAt = time.Now()
			return nil
		}).
		Times(1)

	w := httptest.NewRecorder()
	router.ServeHTTP(w, httpReq)

	assert.Equal(t, http.StatusCreated, w.Code)

	var result domain.Subscription
	err := json.Unmarshal(w.Body.Bytes(), &result)
	require.NoError(t, err)
	assert.Equal(t, "Netflix", result.ServiceName)
	assert.Equal(t, 599, result.Price)
}

func TestHandlerCreateSubscriptionInvalidRequest(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	mockService := mock_handlers.NewMockSubHandlersService(ctrl)
	logger := slog.New(slog.NewTextHandler(os.Stdout, nil)) // ✅ Правильный logger
	handler := NewHandler(mockService, logger)

	gin.SetMode(gin.TestMode)
	router := gin.New()
	router.POST("/api/v1/subscriptions", handler.CreateSubscription)

	// Некорректный JSON - НЕ вызывает сервис
	httpReq, _ := http.NewRequest("POST", "/api/v1/subscriptions", bytes.NewReader([]byte("invalid json")))
	httpReq.Header.Set("Content-Type", "application/json")

	w := httptest.NewRecorder()
	router.ServeHTTP(w, httpReq)

	assert.Equal(t, http.StatusBadRequest, w.Code)
}

func TestHandlerCreateSubscriptionInvalidPrice(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	mockService := mock_handlers.NewMockSubHandlersService(ctrl)
	logger := slog.New(slog.NewTextHandler(os.Stdout, nil))
	handler := NewHandler(mockService, logger)

	gin.SetMode(gin.TestMode)
	router := gin.New()
	router.POST("/api/v1/subscriptions", handler.CreateSubscription)

	req := CreateRequest{
		ServiceName: "Netflix",
		Price:       -100,
		UserID:      "60601fee-2bf1-4721-ae6f-7636e79a0cba",
		StartDate:   "07-2025",
	}

	body, _ := json.Marshal(req)
	httpReq, _ := http.NewRequest("POST", "/api/v1/subscriptions", bytes.NewReader(body))
	httpReq.Header.Set("Content-Type", "application/json")

	w := httptest.NewRecorder()
	router.ServeHTTP(w, httpReq)

	assert.Equal(t, http.StatusBadRequest, w.Code)
}

func TestHandlerGetSubscription(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	mockService := mock_handlers.NewMockSubHandlersService(ctrl)
	logger := slog.New(slog.NewTextHandler(os.Stdout, nil))
	handler := NewHandler(mockService, logger)

	gin.SetMode(gin.TestMode)
	router := gin.New()
	router.GET("/api/v1/subscriptions/:id", handler.GetSubscription)

	expectedSub := &domain.Subscription{
		ID:          1,
		ServiceName: "Netflix",
		Price:       599,
		UserID:      "60601fee-2bf1-4721-ae6f-7636e79a0cba",
		StartDate:   time.Date(2025, 7, 1, 0, 0, 0, 0, time.UTC),
		CreatedAt:   time.Now(),
		UpdatedAt:   time.Now(),
	}

	mockService.EXPECT().
		Get(gomock.Any(), 1).
		Return(expectedSub, nil).
		Times(1)

	httpReq, _ := http.NewRequest("GET", "/api/v1/subscriptions/1", nil)
	w := httptest.NewRecorder()
	router.ServeHTTP(w, httpReq)

	assert.Equal(t, http.StatusOK, w.Code)

	var result domain.Subscription
	require.NoError(t, json.Unmarshal(w.Body.Bytes(), &result)) // ✅ require
	assert.Equal(t, expectedSub.ServiceName, result.ServiceName)
	assert.Equal(t, expectedSub.Price, result.Price)
}

// ... остальные тесты аналогично с logger := slog.New(slog.NewTextHandler(os.Stdout, nil))

func TestHandlerGetSubscriptionNotFound(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	mockService := mock_handlers.NewMockSubHandlersService(ctrl)
	logger := slog.New(slog.NewTextHandler(os.Stdout, nil))
	handler := NewHandler(mockService, logger)

	gin.SetMode(gin.TestMode)
	router := gin.New()
	router.GET("/api/v1/subscriptions/:id", handler.GetSubscription)

	mockService.EXPECT().
		Get(gomock.Any(), 999).
		Return(nil, domain.ErrSubscriptionNotFound).
		Times(1)

	httpReq, _ := http.NewRequest("GET", "/api/v1/subscriptions/999", nil)
	w := httptest.NewRecorder()
	router.ServeHTTP(w, httpReq)

	assert.Equal(t, http.StatusNotFound, w.Code)
}

func TestHandlerDeleteSubscription(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	mockService := mock_handlers.NewMockSubHandlersService(ctrl)
	logger := slog.New(slog.NewTextHandler(os.Stdout, nil))
	handler := NewHandler(mockService, logger)

	gin.SetMode(gin.TestMode)
	router := gin.New()
	router.DELETE("/api/v1/subscriptions/:id", handler.DeleteSubscription)

	mockService.EXPECT().
		Delete(gomock.Any(), 1).
		Return(nil).
		Times(1)

	httpReq, _ := http.NewRequest("DELETE", "/api/v1/subscriptions/1", nil)
	w := httptest.NewRecorder()
	router.ServeHTTP(w, httpReq)

	assert.Equal(t, http.StatusNoContent, w.Code)
}

func TestHandlerListSubscriptions(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	mockService := mock_handlers.NewMockSubHandlersService(ctrl)
	logger := slog.New(slog.NewTextHandler(os.Stdout, nil))
	handler := NewHandler(mockService, logger)

	gin.SetMode(gin.TestMode)
	router := gin.New()
	router.GET("/api/v1/subscriptions", handler.ListSubscriptions)

	subs := []domain.Subscription{
		{
			ID:          1,
			ServiceName: "Netflix",
			Price:       599,
			UserID:      "60601fee-2bf1-4721-ae6f-7636e79a0cba",
		},
		{
			ID:          2,
			ServiceName: "Spotify",
			Price:       169,
			UserID:      "60601fee-2bf1-4721-ae6f-7636e79a0cba",
		},
	}

	mockService.EXPECT().
		List(gomock.Any(), gomock.Any()).
		Return(subs, nil).
		Times(1)

	httpReq, _ := http.NewRequest("GET", "/api/v1/subscriptions", nil)
	w := httptest.NewRecorder()
	router.ServeHTTP(w, httpReq)

	assert.Equal(t, http.StatusOK, w.Code)

	var result []domain.Subscription
	require.NoError(t, json.Unmarshal(w.Body.Bytes(), &result))
	assert.Len(t, result, 2)
	assert.Equal(t, "Netflix", result[0].ServiceName)
}

func TestHandlerListSubscriptionsEmpty(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	mockService := mock_handlers.NewMockSubHandlersService(ctrl)
	logger := slog.New(slog.NewTextHandler(os.Stdout, nil))
	handler := NewHandler(mockService, logger)

	gin.SetMode(gin.TestMode)
	router := gin.New()
	router.GET("/api/v1/subscriptions", handler.ListSubscriptions)

	mockService.EXPECT().
		List(gomock.Any(), gomock.Any()).
		Return([]domain.Subscription{}, nil).
		Times(1)

	httpReq, _ := http.NewRequest("GET", "/api/v1/subscriptions", nil)
	w := httptest.NewRecorder()
	router.ServeHTTP(w, httpReq)

	assert.Equal(t, http.StatusOK, w.Code)

	var result []domain.Subscription
	require.NoError(t, json.Unmarshal(w.Body.Bytes(), &result))
	assert.Len(t, result, 0)
}

func TestHandlerSumByPeriod(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	mockService := mock_handlers.NewMockSubHandlersService(ctrl)
	logger := slog.New(slog.NewTextHandler(os.Stdout, nil))
	handler := NewHandler(mockService, logger)

	gin.SetMode(gin.TestMode)
	router := gin.New()
	router.GET("/api/v1/subscriptions/summary", handler.SumByPeriod)

	mockService.EXPECT().
		SumByPeriod(gomock.Any(), gomock.Any()).
		Return(1368, nil).
		Times(1)

	httpReq, _ := http.NewRequest("GET", "/api/v1/subscriptions/summary?from=07-2025&to=10-2025", nil)
	w := httptest.NewRecorder()
	router.ServeHTTP(w, httpReq)

	assert.Equal(t, http.StatusOK, w.Code)

	var result domain.SumResponse
	require.NoError(t, json.Unmarshal(w.Body.Bytes(), &result))
	assert.Equal(t, 1368, result.Total)
}

func ptrInt(i int) *int {
	return &i
}

func ptrString(s string) *string {
	return &s
}
