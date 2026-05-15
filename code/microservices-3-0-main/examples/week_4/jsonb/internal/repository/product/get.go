package product

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"

	"github.com/jackc/pgx/v5"

	errs "github.com/olezhek28-courses/microservices-course-examples/examples/week_4/jsonb/internal/errors"
	"github.com/olezhek28-courses/microservices-course-examples/examples/week_4/jsonb/internal/model"
)

// Get получает товар по ID. JSONB-колонка десериализуется через json.Unmarshal
func (r *repository) Get(ctx context.Context, id string) (model.Product, error) {
	const query = `SELECT id, name, product_type, properties, created_at, updated_at
		FROM products WHERE id = $1`

	var (
		p          model.Product
		propsBytes []byte // JSONB читается как []byte
	)

	err := r.pool.QueryRow(ctx, query, id).Scan(
		&p.ID, &p.Name, &p.ProductType, &propsBytes, &p.CreatedAt, &p.UpdatedAt,
	)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return model.Product{}, errs.ErrProductNotFound
		}

		return model.Product{}, fmt.Errorf("получить товар: %w", err)
	}

	// Десериализуем JSONB из []byte в структуру
	if err = json.Unmarshal(propsBytes, &p.Properties); err != nil {
		return model.Product{}, fmt.Errorf("десериализовать properties: %w", err)
	}

	return p, nil
}
