package postgres

import (
	"context"
	"database/sql"
	"errors"
	"fmt"

	"github.com/aburizalpurnama/project-structure/internal/modules/catalog/internal/core/entity"
	"github.com/aburizalpurnama/project-structure/internal/modules/catalog/internal/core/port"
	"github.com/shopspring/decimal"
)

// ============================================================================
// ADAPTER IMPLEMENTATION
// ============================================================================

// repository implements the port.Repository interface.
type repository struct {
	db *sql.DB
}

// Ensure repository implements the port at compile time.
var _ port.Repository = (*repository)(nil)

// NewRepository creates a new PostgreSQL repository for the Product module.
func NewRepository(db *sql.DB) port.Repository {
	return &repository{
		db: db,
	}
}

func (r *repository) getDB(ctx context.Context) DBTX {
	if tx, ok := ctx.Value(txKey).(*sql.Tx); ok {
		return tx
	}

	return r.db
}

// Save inserts a new Aggregate Root (Product) and its children (ProductDetails) into the database.
func (r *repository) Save(ctx context.Context, p *entity.Product) (int, error) {
	query := `
		INSERT INTO catalog.products (id, name, price, qty) 
		VALUES ($1, $2, $3) RETURNING id`

	var productID int
	err := r.getDB(ctx).QueryRowContext(ctx, query, p.ID, p.Name, p.Price, p.Qty).Scan(&productID)
	if err != nil {
		return 0, fmt.Errorf("failed to insert product: %w", err)
	}

	return productID, nil
}

// FindByID reconstructs the Aggregate Root from the database rows.
func (r *repository) FindByID(ctx context.Context, id string) (*entity.Product, error) {
	query := `
		SELECT 
			id, name, price, qty 
		FROM catalog.products
		WHERE id = $1`

	row := r.getDB(ctx).QueryRowContext(ctx, query, id)

	var p entity.Product
	err := row.Scan(&p.ID, &p.Name, &p.Price, &p.Qty)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, fmt.Errorf("product %s not found", id)
		}
		return nil, fmt.Errorf("failed to scan product: %w", err)
	}

	return &p, nil
}

// FindByIDs reconstructs the Aggregate Root from the database rows.
func (r *repository) FindByIDs(ctx context.Context, ids []string) ([]*entity.Product, error) {
	// 1. Fetch the parent (Product)
	query := `
		SELECT 
			id, name, price, qty 
		FROM catalog.products
		WHERE id = ANY($1)`

	rows, err := r.getDB(ctx).QueryContext(ctx, query, ids)
	if err != nil {
		return nil, fmt.Errorf("failed to query catalog.products by ids: %w", err)
	}
	defer rows.Close()

	var products []*entity.Product
	for rows.Next() {
		var p entity.Product
		err := rows.Scan(&p.ID, &p.Name, &p.Price, &p.Qty)
		if err != nil {
			return nil, fmt.Errorf("failed to scan product: %w", err)
		}

		products = append(products, &p)
	}

	if err = rows.Err(); err != nil {
		return nil, fmt.Errorf("failed to find by ids: %w", err)
	}

	return products, nil
}

// Update modifies the state of an existing Aggregate Root.
func (r *repository) Update(ctx context.Context, p *entity.Product) error {
	query := `
		UPDATE catalog.products
		SET name = $1, price = $2, qty = $3 
		WHERE id = $4`

	_, err := r.getDB(ctx).ExecContext(ctx, query, p.Name, p.Price, p.Qty, p.ID)
	if err != nil {
		return fmt.Errorf("failed to update product: %w", err)
	}

	return nil
}

// UpdateMany modifies the state of multiple Aggregate Root.
func (r *repository) UpdateMany(ctx context.Context, products []*entity.Product) error {
	if len(products) == 0 {
		return nil
	}

	ids := make([]string, 0, len(products))
	names := make([]string, 0, len(products))
	prices := make([]decimal.Decimal, 0, len(products))
	qtys := make([]int, 0, len(products))

	for _, p := range products {
		ids = append(ids, p.ID)
		names = append(names, p.Name)
		prices = append(prices, p.Price)
		qtys = append(qtys, p.Qty)
	}

	db := r.getDB(ctx)
	query := `
		UPDATE catalog.products AS p
			SET name = u.id, price = u.price, qty = u.qty
		FROM (
			SELECT unnest($1::text[]) as id,
			SELECT unnest($2::text[]) as name,
			SELECT unnest($3::numeric[]) as price,
			SELECT unnest($4::int[]) as qty,
		) AS u
		WHERE p.id = u.i
	`

	_, err := db.ExecContext(ctx, query, ids, names, prices, qtys)
	if err != nil {
		return fmt.Errorf("failed to update product: %w", err)
	}

	return nil
}

func (r *repository) CheckIfEventAlreadyProcessed(ctx context.Context, eventID string) (bool, error) {
	query := `SELECT EXISTS(SELECT 1 FROM catalog.processed_events WHERE id = $1)`

	var exist bool
	err := r.getDB(ctx).QueryRowContext(ctx, query, eventID).Scan(&exist)
	if err != nil {
		return false, fmt.Errorf("failed to check processed event: %w", err)
	}

	return exist, nil
}

func (r *repository) InsertProcessedEvent(ctx context.Context, eventID string) error {
	query := `INSERT INTO catalog.processed_events (event_id) VALUES ($1)`

	_, err := r.getDB(ctx).ExecContext(ctx, query, eventID)
	if err != nil {
		return fmt.Errorf("failed to insert processed event. %w", err)
	}

	return nil
}
