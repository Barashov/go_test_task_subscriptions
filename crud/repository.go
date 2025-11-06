package crud

import (
	"context"
	"database/sql"
	"fmt"
	"subscription-service/schemas"
	"time"
)

type Repository struct {
	db *sql.DB
}

func NewRepository(db *sql.DB) *Repository {
	return &Repository{db: db}
}

func (r *Repository) Create(ctx context.Context, sub *schemas.Subscription) (*schemas.Subscription, error) {
	query := `
		INSERT INTO subscriptions (service_name, price, user_id, start_date, end_date)
		VALUES ($1, $2, $3, $4, $5)
		RETURNING id
	`

	var id string
	err := r.db.QueryRowContext(ctx, query,
		sub.ServiceName,
		sub.Price,
		sub.UserID,
		sub.StartDate,
		sub.EndDate,
	).Scan(&id)

	if err != nil {
		return nil, err
	}

	sub.ID = id
	return sub, nil
}

func (r *Repository) GetAll(ctx context.Context) ([]schemas.Subscription, error) {
	rows, err := r.db.QueryContext(ctx, `
		SELECT id, service_name, price, user_id, start_date, end_date
		FROM subscriptions
		ORDER BY start_date DESC
	`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var subs []schemas.Subscription

	for rows.Next() {
		var s schemas.Subscription
		var endDate sql.NullTime
		if err := rows.Scan(&s.ID, &s.ServiceName, &s.Price, &s.UserID, &s.StartDate, &endDate); err != nil {
			return nil, err
		}
		if endDate.Valid {
			s.EndDate = &endDate.Time
		}
		subs = append(subs, s)
	}

	return subs, nil
}

func (r *Repository) GetByID(ctx context.Context, id string) (*schemas.Subscription, error) {
	query := `
		SELECT id, service_name, price, user_id, start_date, end_date
		FROM subscriptions
		WHERE id = $1
	`
	row := r.db.QueryRowContext(ctx, query, id)

	var s schemas.Subscription
	var endDate sql.NullTime
	if err := row.Scan(&s.ID, &s.ServiceName, &s.Price, &s.UserID, &s.StartDate, &endDate); err != nil {
		return nil, err
	}
	if endDate.Valid {
		s.EndDate = &endDate.Time
	}

	return &s, nil
}

func (r *Repository) Update(ctx context.Context, sub *schemas.Subscription) error {
	query := `
		UPDATE subscriptions
		SET service_name = $1, price = $2, user_id = $3, start_date = $4, end_date = $5
		WHERE id = $6
	`
	_, err := r.db.ExecContext(ctx, query,
		sub.ServiceName,
		sub.Price,
		sub.UserID,
		sub.StartDate,
		sub.EndDate,
		sub.ID,
	)
	return err
}

func (r *Repository) Delete(ctx context.Context, id string) error {
	_, err := r.db.ExecContext(ctx, "DELETE FROM subscriptions WHERE id = $1", id)
	return err
}

func (r *Repository) FindForPeriod(
	ctx context.Context,
	from, to time.Time,
	userID, serviceName *string,
) ([]schemas.Subscription, error) {
	query := `
		SELECT id, service_name, price, user_id, start_date, end_date
		FROM subscriptions
		WHERE start_date <= $1
		  AND (end_date IS NULL OR end_date >= $2)
	`

	args := []interface{}{to, from}
	argIndex := 3

	if userID != nil {
		query += fmt.Sprintf(" AND user_id = $%d", argIndex)
		args = append(args, *userID)
		argIndex++
	}
	if serviceName != nil {
		query += fmt.Sprintf(" AND service_name = $%d", argIndex)
		args = append(args, *serviceName)
	}

	rows, err := r.db.QueryContext(ctx, query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var subs []schemas.Subscription
	for rows.Next() {
		var s schemas.Subscription
		var endDate sql.NullTime
		if err := rows.Scan(&s.ID, &s.ServiceName, &s.Price, &s.UserID, &s.StartDate, &endDate); err != nil {
			return nil, err
		}
		if endDate.Valid {
			s.EndDate = &endDate.Time
		}
		subs = append(subs, s)
	}

	return subs, nil
}
