package store

import (
	"context"
	"errors"
	"fmt"
	"strings"

	"github.com/example/subscription-service/internal/model"
	"github.com/jmoiron/sqlx"
)

type Store struct {
	db *sqlx.DB
}

func New(db *sqlx.DB) *Store { return &Store{db: db} }

func (s *Store) CreateSubscription(ctx context.Context, req model.CreateSubscriptionRequest) (string, error) {
	sm, sy, err := model.ParseMonthYear(req.StartDate)
	if err != nil {
		return "", err
	}
	var em, ey *int
	if req.EndDate != nil {
		mm, yy, err := model.ParseMonthYear(*req.EndDate)
		if err != nil {
			return "", err
		}
		em = &mm
		ey = &yy
	}

	var id string
	q := `INSERT INTO subscriptions (service_name, price, user_id, start_month, start_year, end_month, end_year) 
          VALUES ($1,$2,$3,$4,$5,$6,$7) RETURNING id`
	err = s.db.QueryRowContext(ctx, q, req.ServiceName, req.Price, req.UserID, sm, sy, em, ey).Scan(&id)
	if err != nil {
		return "", err
	}
	return id, nil
}

func (s *Store) GetSubscription(ctx context.Context, id string) (*model.Subscription, error) {
	var sub model.Subscription
	q := `SELECT * FROM subscriptions WHERE id=$1`
	if err := s.db.GetContext(ctx, &sub, q, id); err != nil {
		return nil, err
	}
	return &sub, nil
}

func (s *Store) UpdateSubscription(ctx context.Context, id string, req model.CreateSubscriptionRequest) error {
	sm, sy, err := model.ParseMonthYear(req.StartDate)
	if err != nil {
		return err
	}
	var em, ey *int
	if req.EndDate != nil {
		mm, yy, err := model.ParseMonthYear(*req.EndDate)
		if err != nil {
			return err
		}
		em = &mm
		ey = &yy
	}
	q := `UPDATE subscriptions SET service_name=$1, price=$2, user_id=$3, start_month=$4, start_year=$5, end_month=$6, end_year=$7, updated_at=now() WHERE id=$8`
	res, err := s.db.ExecContext(ctx, q, req.ServiceName, req.Price, req.UserID, sm, sy, em, ey, id)
	if err != nil {
		return err
	}
	rows, _ := res.RowsAffected()
	if rows == 0 {
		return errors.New("not found")
	}
	return nil
}

func (s *Store) DeleteSubscription(ctx context.Context, id string) error {
	q := `DELETE FROM subscriptions WHERE id=$1`
	res, err := s.db.ExecContext(ctx, q, id)
	if err != nil {
		return err
	}
	rows, _ := res.RowsAffected()
	if rows == 0 {
		return errors.New("not found")
	}
	return nil
}

func (s *Store) ListSubscriptions(ctx context.Context, limit, offset int) ([]model.Subscription, error) {
	var out []model.Subscription
	q := `SELECT * FROM subscriptions ORDER BY created_at DESC LIMIT $1 OFFSET $2`
	if err := s.db.SelectContext(ctx, &out, q, limit, offset); err != nil {
		return nil, err
	}
	return out, nil
}

// Общая стоимость за данный период (включительно). Формат периода: начало месяца, начальный год, конечный месяц, конечный год на конец года. || startMonth,startYear, endMonth,endYear
// Фильтрация по необязательным user_id и service_name (частичное совпадение)
func (s *Store) SumPriceForPeriod(ctx context.Context, startMonth, startYear, endMonth, endYear int, userID, serviceName *string) (int64, error) {
	var args []interface{}
	var where []string
	idx := 1
	if userID != nil {
		where = append(where, fmt.Sprintf("user_id=$%d", idx))
		args = append(args, *userID)
		idx++
	}
	if serviceName != nil {
		where = append(where, fmt.Sprintf("service_name ILIKE $%d", idx))
		args = append(args, "%"+*serviceName+"%")
		idx++
	}
	q := "SELECT * FROM subscriptions"
	if len(where) > 0 {
		q += " WHERE " + strings.Join(where, " AND ")
	}
	var subs []model.Subscription
	if err := s.db.SelectContext(ctx, &subs, q, args...); err != nil {
		return 0, err
	}

	months := func(m, y int) int { return y*12 + (m - 1) }
	periodStart := months(startMonth, startYear)
	periodEnd := months(endMonth, endYear)

	var total int64
	for _, ssub := range subs {
		sStart := months(ssub.StartMonth, ssub.StartYear)
		sEnd := periodEnd
		if ssub.EndMonth != nil && ssub.EndYear != nil {
			sEnd = months(*ssub.EndMonth, *ssub.EndYear)
		} else {
			sEnd = periodEnd
		}
		if sEnd < periodStart || sStart > periodEnd {
			continue
		}
		from := max(periodStart, sStart)
		to := min(periodEnd, sEnd)
		monthsCount := to - from + 1
		if monthsCount <= 0 {
			continue
		}
		total += int64(monthsCount * ssub.Price)
	}
	return total, nil
}

func min(a, b int) int {
	if a < b {
		return a
	}
	return b
}
func max(a, b int) int {
	if a > b {
		return a
	}
	return b
}
