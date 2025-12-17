package storage

import (
	"context"
	"fmt"
	"log/slog"
	"os"
	"strconv"
	"testing"
	"time"

	"effective-test/internal/config"
	"effective-test/internal/domain"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"github.com/stretchr/testify/suite"
)

type RepositoryTestSuite struct {
	suite.Suite
	postgres *Postgres
	logger   *slog.Logger
}

func (suite *RepositoryTestSuite) SetupSuite() {
	// Конфиг для тестовой БД
	cfg := &config.Config{
		Postgres: config.PostgresConfig{
			Host:     getEnv("TEST_DB_HOST", "localhost"),
			Port:     getEnvInt("TEST_DB_PORT", 5432),
			User:     getEnv("TEST_DB_USER", "postgres"),
			Password: getEnv("TEST_DB_PASSWORD", "1"),
			Database: getEnv("TEST_DB_NAME", "postgres"),
			SSLMode:  "disable",
		},
	}

	// Логгер
	suite.logger = slog.New(slog.NewTextHandler(os.Stdout, &slog.HandlerOptions{
		Level: slog.LevelDebug,
	}))

	// Подключение
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	pg, err := NewPostgres(ctx, cfg, suite.logger)
	require.NoError(suite.T(), err)
	suite.postgres = pg

	// Создание таблицы
	suite.createTable()
}

func (suite *RepositoryTestSuite) TearDownSuite() {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	suite.postgres.Pool.Exec(ctx, "DROP TABLE IF EXISTS subscriptions")
	suite.postgres.Pool.Close()
}

func (suite *RepositoryTestSuite) SetupTest() {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	// Очистка перед каждым тестом
	suite.postgres.Pool.Exec(ctx, "DELETE FROM subscriptions")
}

func (suite *RepositoryTestSuite) createTable() {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	_, err := suite.postgres.Pool.Exec(ctx, `
		DROP TABLE IF EXISTS subscriptions;
		CREATE TABLE subscriptions (
			id SERIAL PRIMARY KEY,
			service_name TEXT NOT NULL,
			price INTEGER NOT NULL,
			user_id UUID NOT NULL,
			start_date DATE NOT NULL,
			end_date DATE,
			created_at TIMESTAMP NOT NULL DEFAULT NOW(),
			updated_at TIMESTAMP NOT NULL DEFAULT NOW()
		);
		CREATE INDEX idx_subscriptions_user_id ON subscriptions(user_id);
		CREATE INDEX idx_subscriptions_service_name ON subscriptions(service_name);
	`)
	require.NoError(suite.T(), err)
}

func (suite *RepositoryTestSuite) TestCreate() {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	sub := &domain.Subscription{
		ServiceName: "Netflix",
		Price:       599,
		UserID:      "60601fee-2bf1-4721-ae6f-7636e79a0cba",
		StartDate:   time.Date(2025, 7, 1, 0, 0, 0, 0, time.UTC),
	}

	err := suite.postgres.Repository.Create(ctx, sub)
	require.NoError(suite.T(), err)
	assert.NotZero(suite.T(), sub.ID)
	assert.NotZero(suite.T(), sub.CreatedAt)
}

func (suite *RepositoryTestSuite) TestGet() {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	// Создаём
	sub := &domain.Subscription{
		ServiceName: "Netflix",
		Price:       599,
		UserID:      "60601fee-2bf1-4721-ae6f-7636e79a0cba",
		StartDate:   time.Date(2025, 7, 1, 0, 0, 0, 0, time.UTC),
	}
	err := suite.postgres.Repository.Create(ctx, sub)
	require.NoError(suite.T(), err)

	// Получаем
	retrieved, err := suite.postgres.Repository.Get(ctx, sub.ID)
	require.NoError(suite.T(), err)
	assert.Equal(suite.T(), sub.ServiceName, retrieved.ServiceName)
	assert.Equal(suite.T(), sub.Price, retrieved.Price)
	assert.Equal(suite.T(), sub.UserID, retrieved.UserID)
}

func (suite *RepositoryTestSuite) TestGetNotFound() {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	_, err := suite.postgres.Repository.Get(ctx, 9999)
	assert.Error(suite.T(), err)
}

func (suite *RepositoryTestSuite) TestUpdate() {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	// Создаём
	sub := &domain.Subscription{
		ServiceName: "Spotify",
		Price:       169,
		UserID:      "60601fee-2bf1-4721-ae6f-7636e79a0cba",
		StartDate:   time.Date(2025, 7, 1, 0, 0, 0, 0, time.UTC),
	}
	err := suite.postgres.Repository.Create(ctx, sub)
	require.NoError(suite.T(), err)

	// Обновляем
	sub.Price = 199
	sub.ServiceName = "Spotify Premium"
	err = suite.postgres.Repository.Update(ctx, sub)
	require.NoError(suite.T(), err)

	// Проверяем
	updated, err := suite.postgres.Repository.Get(ctx, sub.ID)
	require.NoError(suite.T(), err)
	assert.Equal(suite.T(), 199, updated.Price)
	assert.Equal(suite.T(), "Spotify Premium", updated.ServiceName)
}

func (suite *RepositoryTestSuite) TestDelete() {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	// Создаём
	sub := &domain.Subscription{
		ServiceName: "Disney+",
		Price:       699,
		UserID:      "60601fee-2bf1-4721-ae6f-7636e79a0cba",
		StartDate:   time.Date(2025, 7, 1, 0, 0, 0, 0, time.UTC),
	}
	err := suite.postgres.Repository.Create(ctx, sub)
	require.NoError(suite.T(), err)

	// Удаляем
	err = suite.postgres.Repository.Delete(ctx, sub.ID)
	require.NoError(suite.T(), err)

	// Проверяем, что удалена
	_, err = suite.postgres.Repository.Get(ctx, sub.ID)
	assert.Error(suite.T(), err)
}

func (suite *RepositoryTestSuite) TestList() {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	userID := "60601fee-2bf1-4721-ae6f-7636e79a0cba"

	// Создаём несколько
	for i := 1; i <= 3; i++ {
		sub := &domain.Subscription{
			ServiceName: fmt.Sprintf("Service %d", i),
			Price:       100 * i,
			UserID:      userID,
			StartDate:   time.Date(2025, 7, 1, 0, 0, 0, 0, time.UTC),
		}
		err := suite.postgres.Repository.Create(ctx, sub)
		require.NoError(suite.T(), err)
	}

	// Получаем список
	filter := domain.ListFilter{
		UserID: &userID,
		Limit:  10,
		Offset: 0,
	}
	subs, err := suite.postgres.Repository.List(ctx, filter)
	require.NoError(suite.T(), err)
	assert.GreaterOrEqual(suite.T(), len(subs), 3)
}

func (suite *RepositoryTestSuite) TestListWithServiceFilter() {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	userID := "60601fee-2bf1-4721-ae6f-7636e79a0cba"
	serviceName := "Netflix"

	// Создаём подписки с разными сервисами
	sub1 := &domain.Subscription{
		ServiceName: serviceName,
		Price:       599,
		UserID:      userID,
		StartDate:   time.Date(2025, 7, 1, 0, 0, 0, 0, time.UTC),
	}
	sub2 := &domain.Subscription{
		ServiceName: "Spotify",
		Price:       169,
		UserID:      userID,
		StartDate:   time.Date(2025, 7, 1, 0, 0, 0, 0, time.UTC),
	}

	err := suite.postgres.Repository.Create(ctx, sub1)
	require.NoError(suite.T(), err)
	err = suite.postgres.Repository.Create(ctx, sub2)
	require.NoError(suite.T(), err)

	// Фильтруем по сервису
	filter := domain.ListFilter{
		ServiceName: &serviceName,
		Limit:       10,
		Offset:      0,
	}
	subs, err := suite.postgres.Repository.List(ctx, filter)
	require.NoError(suite.T(), err)
	assert.Len(suite.T(), subs, 1)
	assert.Equal(suite.T(), serviceName, subs[0].ServiceName)
}

func (suite *RepositoryTestSuite) TestSumByPeriod() {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	userID := "60601fee-2bf1-4721-ae6f-7636e79a0cba"
	from := time.Date(2025, 7, 1, 0, 0, 0, 0, time.UTC)
	to := time.Date(2025, 7, 31, 0, 0, 0, 0, time.UTC)

	// Создаём подписки
	sub1 := &domain.Subscription{
		ServiceName: "Netflix",
		Price:       599,
		UserID:      userID,
		StartDate:   from,
	}
	sub2 := &domain.Subscription{
		ServiceName: "Spotify",
		Price:       169,
		UserID:      userID,
		StartDate:   from,
	}

	err := suite.postgres.Repository.Create(ctx, sub1)
	require.NoError(suite.T(), err)
	err = suite.postgres.Repository.Create(ctx, sub2)
	require.NoError(suite.T(), err)

	// Считаем сумму
	filter := domain.SumFilter{
		UserID: &userID,
		From:   from,
		To:     to,
	}
	total, err := suite.postgres.Repository.SumByPeriod(ctx, filter)
	require.NoError(suite.T(), err)
	assert.Equal(suite.T(), 768, total)
}

func (suite *RepositoryTestSuite) TestSumByPeriodEmpty() {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	filter := domain.SumFilter{
		From: time.Date(2025, 1, 1, 0, 0, 0, 0, time.UTC),
		To:   time.Date(2025, 1, 31, 0, 0, 0, 0, time.UTC),
	}
	total, err := suite.postgres.Repository.SumByPeriod(ctx, filter)
	require.NoError(suite.T(), err)
	assert.Equal(suite.T(), 0, total)
}

func (suite *RepositoryTestSuite) TestSumByPeriodWithEndDate() {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	userID := "60601fee-2bf1-4721-ae6f-7636e79a0cba"
	startDate := time.Date(2025, 7, 1, 0, 0, 0, 0, time.UTC)
	endDate := time.Date(2025, 9, 30, 0, 0, 0, 0, time.UTC)

	// Создаём подписку с датой окончания
	sub := &domain.Subscription{
		ServiceName: "Netflix",
		Price:       599,
		UserID:      userID,
		StartDate:   startDate,
		EndDate:     &endDate,
	}
	err := suite.postgres.Repository.Create(ctx, sub)
	require.NoError(suite.T(), err)

	// Считаем сумму в период включения
	filter := domain.SumFilter{
		UserID: &userID,
		From:   time.Date(2025, 7, 1, 0, 0, 0, 0, time.UTC),
		To:     time.Date(2025, 9, 30, 0, 0, 0, 0, time.UTC),
	}
	total, err := suite.postgres.Repository.SumByPeriod(ctx, filter)
	require.NoError(suite.T(), err)
	assert.Equal(suite.T(), 599, total)
}

// Вспомогательные функции
func getEnv(key, defaultVal string) string {
	if value, exists := os.LookupEnv(key); exists {
		return value
	}
	return defaultVal
}

func getEnvInt(key string, defaultVal int) int {
	if value, exists := os.LookupEnv(key); exists {
		val, err := strconv.Atoi(value)
		if err == nil {
			return val
		}
	}
	return defaultVal
}

// Запуск тестов
func TestRepositorySuite(t *testing.T) {
	suite.Run(t, new(RepositoryTestSuite))
}
