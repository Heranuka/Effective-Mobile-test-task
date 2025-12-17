package service

import (
	"context"
	"log/slog"
	"testing"
	"time"

	"effective-test/internal/domain"
	mock_service "effective-test/internal/service/mocks"

	"github.com/golang/mock/gomock"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestServiceCreate(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	mockRepo := mock_service.NewMockSubService(ctrl)
	logger := slog.New(slog.NewTextHandler(nil, nil))
	svc := NewService(mockRepo, logger)

	sub := &domain.Subscription{
		ServiceName: "Netflix",
		Price:       599,
		UserID:      "60601fee-2bf1-4721-ae6f-7636e79a0cba",
		StartDate:   time.Date(2025, 7, 1, 0, 0, 0, 0, time.UTC),
	}

	mockRepo.EXPECT().
		Create(gomock.Any(), gomock.Any()).
		DoAndReturn(func(ctx context.Context, s *domain.Subscription) error {
			s.ID = 1
			s.CreatedAt = time.Now()
			s.UpdatedAt = time.Now()
			return nil
		}).
		Times(1)

	err := svc.Create(context.Background(), sub)
	require.NoError(t, err)
	assert.Equal(t, 1, sub.ID)
}

func TestServiceCreateError(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	mockRepo := mock_service.NewMockSubService(ctrl)
	logger := slog.New(slog.NewTextHandler(nil, nil))
	svc := NewService(mockRepo, logger)

	sub := &domain.Subscription{
		ServiceName: "Netflix",
		Price:       599,
		UserID:      "60601fee-2bf1-4721-ae6f-7636e79a0cba",
		StartDate:   time.Date(2025, 7, 1, 0, 0, 0, 0, time.UTC),
	}

	mockRepo.EXPECT().
		Create(gomock.Any(), gomock.Any()).
		Return(domain.ErrDatabaseError).
		Times(1)

	err := svc.Create(context.Background(), sub)
	require.Error(t, err)
	assert.Equal(t, domain.ErrDatabaseError, err)
}

func TestServiceGet(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	mockRepo := mock_service.NewMockSubService(ctrl)
	logger := slog.New(slog.NewTextHandler(nil, nil))
	svc := NewService(mockRepo, logger)

	expectedSub := &domain.Subscription{
		ID:          1,
		ServiceName: "Netflix",
		Price:       599,
		UserID:      "60601fee-2bf1-4721-ae6f-7636e79a0cba",
		StartDate:   time.Date(2025, 7, 1, 0, 0, 0, 0, time.UTC),
	}

	mockRepo.EXPECT().
		Get(gomock.Any(), 1).
		Return(expectedSub, nil).
		Times(1)

	result, err := svc.Get(context.Background(), 1)
	require.NoError(t, err)
	assert.Equal(t, expectedSub, result)
}

func TestServiceGetNotFound(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	mockRepo := mock_service.NewMockSubService(ctrl)
	logger := slog.New(slog.NewTextHandler(nil, nil))
	svc := NewService(mockRepo, logger)

	mockRepo.EXPECT().
		Get(gomock.Any(), 999).
		Return(nil, domain.ErrSubscriptionNotFound).
		Times(1)

	_, err := svc.Get(context.Background(), 999)
	require.Error(t, err)
	assert.Equal(t, domain.ErrSubscriptionNotFound, err)
}

func TestServiceUpdate(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	mockRepo := mock_service.NewMockSubService(ctrl)
	logger := slog.New(slog.NewTextHandler(nil, nil))
	svc := NewService(mockRepo, logger)

	sub := &domain.Subscription{
		ID:          1,
		ServiceName: "Netflix Premium",
		Price:       799,
		UserID:      "60601fee-2bf1-4721-ae6f-7636e79a0cba",
		StartDate:   time.Date(2025, 7, 1, 0, 0, 0, 0, time.UTC),
	}

	mockRepo.EXPECT().
		Update(gomock.Any(), gomock.Any()).
		Return(nil).
		Times(1)

	err := svc.Update(context.Background(), sub)
	require.NoError(t, err)
}

func TestServiceDelete(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	mockRepo := mock_service.NewMockSubService(ctrl)
	logger := slog.New(slog.NewTextHandler(nil, nil))
	svc := NewService(mockRepo, logger)

	mockRepo.EXPECT().
		Delete(gomock.Any(), 1).
		Return(nil).
		Times(1)

	err := svc.Delete(context.Background(), 1)
	require.NoError(t, err)
}

func TestServiceDeleteNotFound(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	mockRepo := mock_service.NewMockSubService(ctrl)
	logger := slog.New(slog.NewTextHandler(nil, nil))
	svc := NewService(mockRepo, logger)

	mockRepo.EXPECT().
		Delete(gomock.Any(), 999).
		Return(domain.ErrSubscriptionNotFound).
		Times(1)

	err := svc.Delete(context.Background(), 999)
	require.Error(t, err)
	assert.Equal(t, domain.ErrSubscriptionNotFound, err)
}

func TestServiceList(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	mockRepo := mock_service.NewMockSubService(ctrl)
	logger := slog.New(slog.NewTextHandler(nil, nil))
	svc := NewService(mockRepo, logger)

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

	filter := domain.ListFilter{Limit: 10, Offset: 0}
	mockRepo.EXPECT().
		List(gomock.Any(), gomock.Any()).
		Return(subs, nil).
		Times(1)

	result, err := svc.List(context.Background(), filter)
	require.NoError(t, err)
	assert.Len(t, result, 2)
	assert.Equal(t, "Netflix", result[0].ServiceName)
}

func TestServiceListWithFilters(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	mockRepo := mock_service.NewMockSubService(ctrl)
	logger := slog.New(slog.NewTextHandler(nil, nil))
	svc := NewService(mockRepo, logger)

	userID := "60601fee-2bf1-4721-ae6f-7636e79a0cba"
	serviceName := "Netflix"

	subs := []domain.Subscription{
		{
			ID:          1,
			ServiceName: serviceName,
			Price:       599,
			UserID:      userID,
		},
	}

	filter := domain.ListFilter{
		UserID:      &userID,
		ServiceName: &serviceName,
		Limit:       10,
		Offset:      0,
	}

	mockRepo.EXPECT().
		List(gomock.Any(), gomock.Any()).
		Return(subs, nil).
		Times(1)

	result, err := svc.List(context.Background(), filter)
	require.NoError(t, err)
	assert.Len(t, result, 1)
	assert.Equal(t, serviceName, result[0].ServiceName)
}

func TestServiceListEmpty(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	mockRepo := mock_service.NewMockSubService(ctrl)
	logger := slog.New(slog.NewTextHandler(nil, nil))
	svc := NewService(mockRepo, logger)

	mockRepo.EXPECT().
		List(gomock.Any(), gomock.Any()).
		Return([]domain.Subscription{}, nil).
		Times(1)

	result, err := svc.List(context.Background(), domain.ListFilter{})
	require.NoError(t, err)
	assert.Len(t, result, 0)
}

func TestServiceSumByPeriod(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	mockRepo := mock_service.NewMockSubService(ctrl)
	logger := slog.New(slog.NewTextHandler(nil, nil))
	svc := NewService(mockRepo, logger)

	filter := domain.SumFilter{
		From: time.Date(2025, 7, 1, 0, 0, 0, 0, time.UTC),
		To:   time.Date(2025, 7, 31, 0, 0, 0, 0, time.UTC),
	}

	mockRepo.EXPECT().
		SumByPeriod(gomock.Any(), gomock.Any()).
		Return(1368, nil).
		Times(1)

	result, err := svc.SumByPeriod(context.Background(), filter)
	require.NoError(t, err)
	assert.Equal(t, 1368, result)
}

func TestServiceSumByPeriodWithUserFilter(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	mockRepo := mock_service.NewMockSubService(ctrl)
	logger := slog.New(slog.NewTextHandler(nil, nil))
	svc := NewService(mockRepo, logger)

	userID := "60601fee-2bf1-4721-ae6f-7636e79a0cba"
	filter := domain.SumFilter{
		UserID: &userID,
		From:   time.Date(2025, 7, 1, 0, 0, 0, 0, time.UTC),
		To:     time.Date(2025, 7, 31, 0, 0, 0, 0, time.UTC),
	}

	mockRepo.EXPECT().
		SumByPeriod(gomock.Any(), gomock.Any()).
		Return(599, nil).
		Times(1)

	result, err := svc.SumByPeriod(context.Background(), filter)
	require.NoError(t, err)
	assert.Equal(t, 599, result)
}

func TestServiceSumByPeriodError(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	mockRepo := mock_service.NewMockSubService(ctrl)
	logger := slog.New(slog.NewTextHandler(nil, nil))
	svc := NewService(mockRepo, logger)

	filter := domain.SumFilter{
		From: time.Date(2025, 7, 1, 0, 0, 0, 0, time.UTC),
		To:   time.Date(2025, 7, 31, 0, 0, 0, 0, time.UTC),
	}

	mockRepo.EXPECT().
		SumByPeriod(gomock.Any(), gomock.Any()).
		Return(0, domain.ErrDatabaseError).
		Times(1)

	_, err := svc.SumByPeriod(context.Background(), filter)
	require.Error(t, err)
	assert.Equal(t, domain.ErrDatabaseError, err)
}
