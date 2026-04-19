package postgres

import (
	"context"
	"database/sql"
	"errors"
	"fmt"

	"github.com/aburizalpurnama/project-structure/internal/modules/ordering/internal/core/entity"
	"github.com/aburizalpurnama/project-structure/internal/modules/ordering/internal/core/port"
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

// NewRepository creates a new PostgreSQL repository for the Order module.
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

// Save inserts a new Aggregate Root (Order) and its children (OrderDetails) into the database.
func (r *repository) Save(ctx context.Context, o *entity.Order) (string, error) {
	db := r.getDB(ctx)

	// 1. Insert the parent (Order)
	insertOrderQuery := `
		INSERT INTO ordering.orders (total_amount, status, created_at) 
		VALUES ($1, $2, $3) RETURNING id`

	var orderID string
	err := db.QueryRowContext(ctx, insertOrderQuery, o.TotalAmount, o.Status, o.CreatedAt).Scan(&orderID)
	if err != nil {
		return "", fmt.Errorf("failed to insert order: %w", err)
	}

	// 2. Insert the children (OrderDetails)
	if len(o.Items) > 0 {
		insertItemQuery := `
			INSERT INTO order.order_details (order_id, product_id, quantity, price) 
			VALUES ($1, $2, $3, $4)`

		// Use a prepared statement for bulk inserts
		stmt, err := db.PrepareContext(ctx, insertItemQuery)
		if err != nil {
			return "", fmt.Errorf("failed to prepare statement for order details: %w", err)
		}
		defer stmt.Close()

		for _, item := range o.Items {
			_, err = stmt.ExecContext(ctx, o.ID, item.ProductID, item.Quantity, item.Price)
			if err != nil {
				return "", fmt.Errorf("failed to insert order detail for product %s: %w", item.ProductID, err)
			}
		}
	}

	return orderID, nil
}

// FindByID reconstructs the Aggregate Root from the database rows.
func (r *repository) FindByID(ctx context.Context, id string) (*entity.Order, error) {
	// 1. Fetch the parent (Order)
	getOrderQuery := `
		SELECT id, total_amount, status, created_at 
		FROM ordering.orders WHERE id = $1`

	row := r.db.QueryRowContext(ctx, getOrderQuery, id)

	var o entity.Order
	err := row.Scan(&o.ID, &o.TotalAmount, &o.Status, &o.CreatedAt)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, fmt.Errorf("order %s not found", id)
		}
		return nil, fmt.Errorf("failed to scan order: %w", err)
	}

	// 2. Fetch the children (OrderDetails)
	getItemsQuery := `
		SELECT product_id, quantity, price 
		FROM order.order_details WHERE order_id = $1`

	rows, err := r.db.QueryContext(ctx, getItemsQuery, id)
	if err != nil {
		return nil, fmt.Errorf("failed to query order details: %w", err)
	}
	defer rows.Close()

	var items []entity.OrderItem
	for rows.Next() {
		var item entity.OrderItem
		if err := rows.Scan(&item.ProductID, &item.Quantity, &item.Price); err != nil {
			return nil, fmt.Errorf("failed to scan order detail: %w", err)
		}
		items = append(items, item)
	}

	// Check for errors encountered during iteration
	if err = rows.Err(); err != nil {
		return nil, fmt.Errorf("error iterating order details: %w", err)
	}

	// 3. Assemble the Aggregate Root
	o.Items = items

	return &o, nil
}

// Update modifies the state of an existing Aggregate Root.
func (r *repository) Update(ctx context.Context, o *entity.Order) error {
	db := r.getDB(ctx)

	// 1. Update the parent (Order)
	updateOrderQuery := `
		UPDATE ordering.orders 
		SET total_amount = $1, status = $2 
		WHERE id = $3`

	_, err := db.ExecContext(ctx, updateOrderQuery, o.TotalAmount, o.Status, o.ID)
	if err != nil {
		return fmt.Errorf("failed to update order: %w", err)
	}

	// 2. Replace the children (OrderDetails)
	// In DDD, it is often safer and easier to delete existing children and re-insert them
	// rather than tracking which items were added, modified, or deleted in memory.
	deleteItemsQuery := `DELETE FROM order.order_details WHERE order_id = $1`
	_, err = db.ExecContext(ctx, deleteItemsQuery, o.ID)
	if err != nil {
		return fmt.Errorf("failed to delete old order details: %w", err)
	}

	if len(o.Items) > 0 {
		insertItemQuery := `
			INSERT INTO order.order_details (order_id, product_id, quantity, price) 
			VALUES ($1, $2, $3, $4)`

		stmt, err := db.PrepareContext(ctx, insertItemQuery)
		if err != nil {
			return fmt.Errorf("failed to prepare statement for order details: %w", err)
		}
		defer stmt.Close()

		for _, item := range o.Items {
			_, err = stmt.ExecContext(ctx, o.ID, item.ProductID, item.Quantity, item.Price)
			if err != nil {
				return fmt.Errorf("failed to re-insert order detail: %w", err)
			}
		}
	}

	return nil
}

// Save inserts a new Aggregate Root (Order) and its children (OrderDetails) into the database.
func (r *repository) SaveOutboxEvent(ctx context.Context, o *entity.Order) (string, error) {
	db := r.getDB(ctx)

	// 1. Insert the parent (Order)
	insertOrderQuery := `
		INSERT INTO ordering.orders (total_amount, status, created_at) 
		VALUES ($1, $2, $3) RETURNING id`

	var orderID string
	err := db.QueryRowContext(ctx, insertOrderQuery, o.TotalAmount, o.Status, o.CreatedAt).Scan(&orderID)
	if err != nil {
		return "", fmt.Errorf("failed to insert order: %w", err)
	}

	// 2. Insert the children (OrderDetails)
	if len(o.Items) > 0 {
		insertItemQuery := `
			INSERT INTO order.order_details (order_id, product_id, quantity, price) 
			VALUES ($1, $2, $3, $4)`

		// Use a prepared statement for bulk inserts
		stmt, err := db.PrepareContext(ctx, insertItemQuery)
		if err != nil {
			return "", fmt.Errorf("failed to prepare statement for order details: %w", err)
		}
		defer stmt.Close()

		for _, item := range o.Items {
			_, err = stmt.ExecContext(ctx, o.ID, item.ProductID, item.Quantity, item.Price)
			if err != nil {
				return "", fmt.Errorf("failed to insert order detail for product %s: %w", item.ProductID, err)
			}
		}
	}

	return orderID, nil
}
