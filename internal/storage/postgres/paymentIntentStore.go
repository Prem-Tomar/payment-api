
package postgres

import (
	"context"
	"database/sql"
	"errors"
	"fmt"

	"github.com/Prem-Tomar/payment-api/internal/application"
	"github.com/jackc/pgx/v5/pgconn"
)

type PaymentIntentStore struct {
	db *sql.DB
}

func NewPaymentIntentStore(db *sql.DB) *PaymentIntentStore {
	return &PaymentIntentStore{
		db: db,
	}
}

func (s *PaymentIntentStore) Save(
	ctx context.Context,
	record application.PaymentIntentRecord,
) error {

	if err := ctx.Err(); err != nil {
		return err
	}

	query := `
		INSERT INTO payment_intents (merchant_id, id)
		VALUES ($1, $2)
	`

	_, err := s.db.ExecContext(
		ctx,
		query,
		record.MerchantID,
		record.ID,
	)

	if err != nil {
		var pgErr *pgconn.PgError

		if errors.As(err, &pgErr) && pgErr.Code == "23505" {
			return application.ErrPaymentIntentAlreadyExists
		}

		return fmt.Errorf("save payment intent: %w", err)
	}

	return nil
}
