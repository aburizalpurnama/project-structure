package service

import (
	"context"
	"fmt"

	"github.com/aburizalpurnama/project-structure/internal/modules/ordering/internal/core/entity"
	"github.com/aburizalpurnama/project-structure/internal/modules/ordering/internal/core/port"
	"github.com/shopspring/decimal"
)

// ============================================================================
// IMPLEMENTATION
// ============================================================================

// service is the unexported implementation of the Service interface.
// This forces consumers to use the NewService constructor.
type service struct {
	txManager port.TxManager
	repo      port.Repository
}

// New is the constructor that injects the required repository.
func New(txManager port.TxManager, repo port.Repository) port.Service {
	return &service{
		txManager: txManager,
		repo:      repo,
	}
}

// CreateOrder initializes a new empty order and persists it to the database.
func (s *service) CreateOrder(ctx context.Context) (*entity.Order, error) {
	// 1. Instantiate the aggregate root using the domain constructor
	newOrder := entity.NewOrder()

	// 2. Persist using the secondary port (repository)
	err := s.txManager.RunInTransaction(ctx, func(ctxTx context.Context) error {
		if _, err := s.repo.Save(ctxTx, newOrder); err != nil {
			// Wrapping the error adds context for the outer layers (e.g., HTTP handler)
			return fmt.Errorf("failed to save new order: %w", err)
		}

		return nil
	})
	if err != nil {
		return nil, err
	}

	return newOrder, nil
}

// AddItemToOrder fetches an existing order, delegates the addition to the domain, and updates it.
func (s *service) AddItemToOrder(ctx context.Context, orderID, productID string, qty int, price decimal.Decimal) error {
	// 1. Fetch the aggregate root from the database
	existingOrder, err := s.repo.FindByID(ctx, orderID)
	if err != nil {
		return fmt.Errorf("failed to find order %s: %w", orderID, err)
	}

	// 2. Execute domain business logic
	// The Aggregate Root handles the state mutation and consistency natively.
	existingOrder.AddItem(productID, qty, price)

	// 3. Persist the mutated state back to the database
	if err := s.repo.Update(ctx, existingOrder); err != nil {
		return fmt.Errorf("failed to update order %s with new items: %w", orderID, err)
	}

	return nil
}

// PayOrder processes the payment against the order total using domain rules.
func (s *service) PayOrder(ctx context.Context, orderID string, amount decimal.Decimal) error {
	// 1. Fetch the aggregate root
	existingOrder, err := s.repo.FindByID(ctx, orderID)
	if err != nil {
		return fmt.Errorf("failed to find order %s: %w", orderID, err)
	}

	// 2. Execute domain business logic
	// The domain returns an error (e.g., ErrInsufficientPayment) if business rules fail.
	if err := existingOrder.Pay(amount); err != nil {
		return fmt.Errorf("payment rejected for order %s: %w", orderID, err)
	}

	// 3. Persist the updated status (e.g., changing from PENDING to PAID)
	if err := s.repo.Update(ctx, existingOrder); err != nil {
		return fmt.Errorf("failed to update paid order %s: %w", orderID, err)
	}

	return nil
}
