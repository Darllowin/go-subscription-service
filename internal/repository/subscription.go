package repository

import (
	"context"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/Darllowin/subscription-service/internal/model"
)

type SubscriptionRepository struct {
	pool *pgxpool.Pool
}

func NewSubscriptionRepository(pool *pgxpool.Pool) *SubscriptionRepository {
	return &SubscriptionRepository{pool: pool}
}

// scanSub читает строку из результата запроса и форматирует даты в MM-YYYY.
// pgx шлёт DATE бинарником → time.Time, сканируем во временные переменные,
// потом преобразуем в человекочитаемые строки для JSON.
func scanSub(row interface{ Scan(dest ...any) error }) (*model.Subscription, error) {
	var (
		id, serviceName, userID string
		price                   int
		startDt                 time.Time
		endDt                   *time.Time
		createdAt, updatedAt    time.Time
	)
	if err := row.Scan(&id, &serviceName, &price, &userID, &startDt, &endDt, &createdAt, &updatedAt); err != nil {
		return nil, err
	}
	startDate := startDt.Format("01-2006")
	var endDate *string
	if endDt != nil {
		s := endDt.Format("01-2006")
		endDate = &s
	}
	return &model.Subscription{
		ID:          id,
		ServiceName: serviceName,
		Price:       price,
		UserID:      userID,
		StartDate:   startDate,
		EndDate:     endDate,
		CreatedAt:   createdAt,
		UpdatedAt:   updatedAt,
	}, nil
}

func (r *SubscriptionRepository) Create(ctx context.Context, req *model.CreateSubscriptionRequest) (*model.Subscription, error) {
	startDate, err := parseMonthYear(req.StartDate)
	if err != nil {
		return nil, fmt.Errorf("parse start_date: %w", err)
	}

	var endDate *time.Time
	if req.EndDate != nil {
		t, err := parseMonthYear(*req.EndDate)
		if err != nil {
			return nil, fmt.Errorf("parse end_date: %w", err)
		}
		endDate = &t
	}

	return scanSub(r.pool.QueryRow(ctx,
		`INSERT INTO subscriptions (service_name, price, user_id, start_date, end_date)
		 VALUES ($1, $2, $3, $4, $5)
		 RETURNING id, service_name, price, user_id, start_date, end_date, created_at, updated_at`,
		req.ServiceName, req.Price, req.UserID, startDate, endDate,
	))
}

func (r *SubscriptionRepository) GetByID(ctx context.Context, id string) (*model.Subscription, error) {
	return scanSub(r.pool.QueryRow(ctx,
		`SELECT id, service_name, price, user_id, start_date, end_date, created_at, updated_at
		 FROM subscriptions WHERE id = $1`, id,
	))
}

func (r *SubscriptionRepository) List(ctx context.Context, q *model.ListSubscriptionsQuery) ([]*model.Subscription, error) {
	query := `SELECT id, service_name, price, user_id, start_date, end_date, created_at, updated_at
		 FROM subscriptions WHERE 1=1`
	args := make([]any, 0)
	argIdx := 1

	if q.UserID != nil && *q.UserID != "" {
		query += fmt.Sprintf(" AND user_id = $%d", argIdx)
		args = append(args, *q.UserID)
		argIdx++
	}
	if q.ServiceName != nil && *q.ServiceName != "" {
		// ILIKE — регистронезависимый поиск по подстроке
		query += fmt.Sprintf(" AND service_name ILIKE $%d", argIdx)
		args = append(args, "%"+*q.ServiceName+"%")
		argIdx++
	}

	query += " ORDER BY created_at DESC"

	limit := q.Limit
	if limit <= 0 {
		limit = 20
	}
	query += fmt.Sprintf(" LIMIT $%d", argIdx)
	args = append(args, limit)
	argIdx++

	offset := q.Offset
	if offset < 0 {
		offset = 0
	}
	query += fmt.Sprintf(" OFFSET $%d", argIdx)
	args = append(args, offset)

	rows, err := r.pool.Query(ctx, query, args...)
	if err != nil {
		return nil, fmt.Errorf("list subscriptions: %w", err)
	}
	defer rows.Close()

	var subs []*model.Subscription
	for rows.Next() {
		sub, err := scanSub(rows)
		if err != nil {
			return nil, fmt.Errorf("scan subscription: %w", err)
		}
		subs = append(subs, sub)
	}

	return subs, nil
}

func (r *SubscriptionRepository) Update(ctx context.Context, id string, req *model.UpdateSubscriptionRequest) (*model.Subscription, error) {
	query := `UPDATE subscriptions SET updated_at = NOW()`
	args := make([]any, 0)
	argIdx := 1

	if req.ServiceName != nil {
		query += fmt.Sprintf(", service_name = $%d", argIdx)
		args = append(args, *req.ServiceName)
		argIdx++
	}
	if req.Price != nil {
		query += fmt.Sprintf(", price = $%d", argIdx)
		args = append(args, *req.Price)
		argIdx++
	}
	if req.StartDate != nil {
		t, err := parseMonthYear(*req.StartDate)
		if err != nil {
			return nil, fmt.Errorf("parse start_date: %w", err)
		}
		query += fmt.Sprintf(", start_date = $%d", argIdx)
		args = append(args, t)
		argIdx++
	}
	if req.EndDate != nil {
		if *req.EndDate == "" {
			query += fmt.Sprintf(", end_date = $%d", argIdx)
			args = append(args, nil)
			argIdx++
		} else {
			t, err := parseMonthYear(*req.EndDate)
			if err != nil {
				return nil, fmt.Errorf("parse end_date: %w", err)
			}
			query += fmt.Sprintf(", end_date = $%d", argIdx)
			args = append(args, t)
			argIdx++
		}
	}

	if argIdx == 1 {
		return r.GetByID(ctx, id)
	}

	query += fmt.Sprintf(" WHERE id = $%d RETURNING id, service_name, price, user_id, start_date, end_date, created_at, updated_at", argIdx)
	args = append(args, id)

	return scanSub(r.pool.QueryRow(ctx, query, args...))
}

func (r *SubscriptionRepository) Delete(ctx context.Context, id string) error {
	tag, err := r.pool.Exec(ctx, `DELETE FROM subscriptions WHERE id = $1`, id)
	if err != nil {
		return fmt.Errorf("delete subscription: %w", err)
	}
	if tag.RowsAffected() == 0 {
		return fmt.Errorf("subscription not found")
	}
	return nil
}

func (r *SubscriptionRepository) CalculateTotalCost(ctx context.Context, q *model.TotalCostQuery) (*model.TotalCostResponse, error) {
	startDate, err := parseMonthYear(q.StartMonth)
	if err != nil {
		return nil, fmt.Errorf("parse start_month: %w", err)
	}
	endDate, err := parseMonthYear(q.EndMonth)
	if err != nil {
		return nil, fmt.Errorf("parse end_month: %w", err)
	}

	if endDate.Before(startDate) {
		return nil, fmt.Errorf("end_month must be after or equal to start_month")
	}

	endDate = endDate.AddDate(0, 1, -1)

	// Ищем подписки, активные хотя бы один день в запрошенном интервале:
	query := `SELECT id, service_name, price, user_id, start_date, end_date
		FROM subscriptions
		WHERE start_date <= $1 AND (end_date IS NULL OR end_date >= $2)`
	args := make([]any, 0)
	args = append(args, endDate, startDate)
	argIdx := 3

	if q.UserID != nil && *q.UserID != "" {
		query += fmt.Sprintf(" AND user_id = $%d", argIdx)
		args = append(args, *q.UserID)
		argIdx++
	}
	if q.ServiceName != nil && *q.ServiceName != "" {
		query += fmt.Sprintf(" AND service_name ILIKE $%d", argIdx)
		args = append(args, "%"+*q.ServiceName+"%")
		argIdx++
	}

	rows, err := r.pool.Query(ctx, query, args...)
	if err != nil {
		return nil, fmt.Errorf("calculate total cost: %w", err)
	}
	defer rows.Close()

	totalCost := 0
	subCount := 0

	for rows.Next() {
		var (
			id          string
			serviceName string
			price       int
			userID      string
			startDt     time.Time
			endDt       *time.Time
		)
		if err := rows.Scan(&id, &serviceName, &price, &userID, &startDt, &endDt); err != nil {
			return nil, fmt.Errorf("scan subscription: %w", err)
		}

		// Пересечение интервалов: [max(start, period_start), min(end, period_end)]
		effectiveStart := startDt
		if startDate.After(effectiveStart) {
			effectiveStart = startDate
		}

		effectiveEnd := endDate
		if endDt != nil && endDt.Before(effectiveEnd) {
			effectiveEnd = *endDt
		}

		months := monthsBetween(effectiveStart, effectiveEnd)
		totalCost += price * months
		subCount++
	}

	return &model.TotalCostResponse{
		TotalCost:         totalCost,
		SubscriptionsUsed: subCount,
	}, nil
}

// parseMonthYear парсит "MM-YYYY" в time.Time.
func parseMonthYear(s string) (time.Time, error) {
	t, err := time.Parse("01-2006", s)
	if err != nil {
		return time.Time{}, fmt.Errorf("invalid date format %q, expected MM-YYYY: %w", s, err)
	}
	return t, nil
}

// monthsBetween считает количество полных месяцев между двумя датами.
func monthsBetween(start, end time.Time) int {
	startMonth := start.Year()*12 + int(start.Month())
	endMonth := end.Year()*12 + int(end.Month())
	if endMonth < startMonth {
		return 0
	}
	return endMonth - startMonth + 1
}
