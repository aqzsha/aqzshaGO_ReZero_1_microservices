package product

import (
	"context"
	"encoding/json"
	"fmt"

	"github.com/olezhek28-courses/microservices-course-examples/examples/week_4/jsonb/internal/model"
)

// Create вставляет новый товар с заранее сгенерированным id (UUID создаётся на сервисном слое).
// Properties сериализуются в JSONB через json.Marshal.
func (r *repository) Create(ctx context.Context, id string, info model.ProductInfo) error {
	const query = `INSERT INTO products (id, name, product_type, properties)
		VALUES ($1, $2, $3, $4)`

	// Сериализуем properties в JSON ([]byte) для вставки в JSONB-колонку
	propsJSON, err := json.Marshal(info.Properties)
	if err != nil {
		return fmt.Errorf("сериализовать properties: %w", err)
	}

	if _, err := r.pool.Exec(ctx, query, id, info.Name, info.ProductType, propsJSON); err != nil {
		return fmt.Errorf("вставить товар: %w", err)
	}

	return nil
}
