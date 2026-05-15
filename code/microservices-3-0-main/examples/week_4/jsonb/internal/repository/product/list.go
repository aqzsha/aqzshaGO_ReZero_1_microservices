package product

import (
	"context"
	"encoding/json"
	"fmt"

	"github.com/olezhek28-courses/microservices-course-examples/examples/week_4/jsonb/internal/model"
)

// List возвращает все товары. Каждая строка содержит JSONB, который десериализуется отдельно
func (r *repository) List(ctx context.Context) ([]model.Product, error) {
	const query = `SELECT id, name, product_type, properties, created_at, updated_at
		FROM products ORDER BY created_at`

	rows, err := r.pool.Query(ctx, query)
	if err != nil {
		return nil, fmt.Errorf("получить список товаров: %w", err)
	}
	defer rows.Close()

	// Нельзя использовать pgx.CollectRows с RowToStructByPos, т.к. properties — это JSONB
	// Десериализуем вручную каждую строку через двухэтапный процесс: Scan → json.Unmarshal
	var products []model.Product
	for rows.Next() {
		var (
			p          model.Product
			propsBytes []byte
		)

		if err = rows.Scan(
			&p.ID, &p.Name, &p.ProductType, &propsBytes, &p.CreatedAt, &p.UpdatedAt,
		); err != nil {
			return nil, fmt.Errorf("считать строку: %w", err)
		}

		if err = json.Unmarshal(propsBytes, &p.Properties); err != nil {
			return nil, fmt.Errorf("десериализовать properties: %w", err)
		}

		products = append(products, p)
	}

	if err = rows.Err(); err != nil {
		return nil, fmt.Errorf("итерация строк: %w", err)
	}

	return products, nil
}
