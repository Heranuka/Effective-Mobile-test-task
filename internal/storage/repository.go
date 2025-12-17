package storage

import (
	"context"
	"effective-test/internal/domain"
	"fmt"
	"log/slog"

	"github.com/jackc/pgx/v5/pgxpool"
)

type Repository struct {
	pool *pgxpool.Pool
	log  *slog.Logger
}

func NewRepository(pool *pgxpool.Pool, log *slog.Logger) *Repository {
	return &Repository{pool: pool, log: log}
}
func (r *Repository) Create(ctx context.Context, s *domain.Subscription) error {
	row := r.pool.QueryRow(ctx, `
		INSERT INTO subscriptions (service_name, price, user_id, start_date, end_date)
		VALUES ($1, $2, $3, $4, $5)
		RETURNING id, created_at, updated_at
	`, s.ServiceName, s.Price, s.UserID, s.StartDate, s.EndDate)

	if err := row.Scan(&s.ID, &s.CreatedAt, &s.UpdatedAt); err != nil {
		r.log.Error("create subscription failed", slog.Any("err", err))
		return err
	}

	r.log.Info("subscription created", slog.Int("id", s.ID), slog.String("user_id", s.UserID))
	return nil
}

func (r *Repository) Get(ctx context.Context, id int) (*domain.Subscription, error) {
	s := &domain.Subscription{}
	err := r.pool.QueryRow(ctx, `
		SELECT id, service_name, price, user_id, start_date, end_date, created_at, updated_at
		FROM subscriptions WHERE id = $1
	`, id).Scan(&s.ID, &s.ServiceName, &s.Price, &s.UserID, &s.StartDate, &s.EndDate, &s.CreatedAt, &s.UpdatedAt)

	if err != nil {
		r.log.Warn("subscription not found", slog.Int("id", id))
		return nil, err
	}

	return s, nil
}

func (r *Repository) Update(ctx context.Context, s *domain.Subscription) error {
	_, err := r.pool.Exec(ctx, `
		UPDATE subscriptions
		SET service_name = $1, price = $2, start_date = $3, end_date = $4, updated_at = NOW()
		WHERE id = $5
	`, s.ServiceName, s.Price, s.StartDate, s.EndDate, s.ID)

	if err != nil {
		r.log.Error("update subscription failed", slog.Int("id", s.ID), slog.Any("err", err))
		return err
	}

	r.log.Info("subscription updated", slog.Int("id", s.ID))
	return nil
}

func (r *Repository) Delete(ctx context.Context, id int) error {
	_, err := r.pool.Exec(ctx, `DELETE FROM subscriptions WHERE id = $1`, id)
	if err != nil {
		r.log.Error("delete subscription failed", slog.Int("id", id), slog.Any("err", err))
		return err
	}

	r.log.Info("subscription deleted", slog.Int("id", id))
	return nil
}

func (r *Repository) List(ctx context.Context, f domain.ListFilter) ([]domain.Subscription, error) {
	query := `SELECT id, service_name, price, user_id, start_date, end_date, created_at, updated_at FROM subscriptions WHERE 1=1`

	args := []interface{}{}
	argCount := 1

	if f.UserID != nil {
		query += fmt.Sprintf(" AND user_id = $%d", argCount)
		args = append(args, *f.UserID)
		argCount++
	}

	if f.ServiceName != nil {
		query += fmt.Sprintf(" AND service_name = $%d", argCount)
		args = append(args, *f.ServiceName)
		argCount++
	}

	query += fmt.Sprintf(" ORDER BY created_at DESC LIMIT $%d OFFSET $%d", argCount, argCount+1)
	args = append(args, f.Limit, f.Offset)

	rows, err := r.pool.Query(ctx, query, args...)
	if err != nil {
		r.log.Error("list query failed", slog.Any("err", err))
		return nil, err
	}
	defer rows.Close()

	var subs []domain.Subscription
	for rows.Next() {
		s := domain.Subscription{}
		if err := rows.Scan(&s.ID, &s.ServiceName, &s.Price, &s.UserID, &s.StartDate, &s.EndDate, &s.CreatedAt, &s.UpdatedAt); err != nil {
			return nil, err
		}
		subs = append(subs, s)
	}

	return subs, rows.Err()
}

func (r *Repository) SumByPeriod(ctx context.Context, f domain.SumFilter) (int, error) {
	query := `
		SELECT COALESCE(SUM(price), 0) as total
		FROM subscriptions
		WHERE start_date <= $1
			AND (end_date IS NULL OR end_date >= $2)
	`

	args := []interface{}{f.To, f.From}
	argCount := 3

	if f.UserID != nil {
		query += fmt.Sprintf(" AND user_id = $%d", argCount)
		args = append(args, *f.UserID)
		argCount++
	}

	if f.ServiceName != nil {
		query += fmt.Sprintf(" AND service_name = $%d", argCount)
		args = append(args, *f.ServiceName)
		argCount++
	}

	var total int
	err := r.pool.QueryRow(ctx, query, args...).Scan(&total)
	if err != nil {
		r.log.Error("sum query failed", slog.Any("err", err))
		return 0, err
	}

	r.log.Info("sum calculated", slog.Int("total", total))
	return total, nil
}
