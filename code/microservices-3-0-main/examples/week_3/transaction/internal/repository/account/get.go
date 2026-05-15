package account

import (
	"context"
	"errors"

	"github.com/jackc/pgx/v5"

	errs "github.com/olezhek28-courses/microservices-course-examples/examples/week_3/transaction/internal/errors"
	"github.com/olezhek28-courses/microservices-course-examples/examples/week_3/transaction/internal/model"
)

func (r *repository) Get(ctx context.Context, uuid string) (model.Account, error) {
	const query = `SELECT uuid, owner, balance, description, created_at, updated_at
		FROM accounts WHERE uuid = $1`

	var a model.Account

	// DefaultTrOrDB: если ctx содержит транзакцию (вызов пришёл из txManager.Do) —
	// запрос выполнится внутри этой транзакции. Иначе — через обычный пул
	err := r.getter.DefaultTrOrDB(ctx, r.pool).QueryRow(ctx, query, uuid).Scan(
		&a.UUID, &a.Owner, &a.Balance, &a.Description, &a.CreatedAt, &a.UpdatedAt,
	)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return model.Account{}, errs.ErrAccountNotFound
		}

		return model.Account{}, err
	}

	return a, nil
}
