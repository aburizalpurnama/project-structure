package service

import (
	"context"
	"fmt"

	"github.com/aburizalpurnama/project-structure/internal/modules/catalog/internal/core/entity"
	"github.com/aburizalpurnama/project-structure/internal/modules/catalog/internal/core/port"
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

// CreateProduct initializes a new empty order and persists it to the database.
func (s *service) CreateProduct(ctx context.Context, req port.CreateProductReq) (*entity.Product, error) {
	price, err := decimal.NewFromString(req.Price)
	if err != nil {
		return nil, err
	}

	newProduct, err := entity.NewProduct(req.Name, price, req.Qty)
	if err != nil {
		return nil, err
	}

	if _, err := s.repo.Save(ctx, newProduct); err != nil {
		return nil, fmt.Errorf("failed to save new order: %w", err)
	}

	return newProduct, nil
}

func (s *service) RestockProduct(ctx context.Context, product_id string, qty int) error {
	products, err := s.repo.FindByIDs(ctx, []string{product_id})
	if err != nil {
		return err
	}

	product := products[0]
	err = product.Restock(qty)
	if err != nil {
		return err
	}

	return s.repo.Update(ctx, product)
}

func (s *service) DispatchProducts(ctx context.Context, req port.DispacthProductsReq) error {
	return s.txManager.RunInTransaction(ctx, func(ctxTx context.Context) error {
		productIds := make([]string, len(req.Products))
		productMap := make(map[string]port.ProductDTO, len((req.Products)))

		for i, p := range req.Products {
			productIds[i] = p.ProductId
			productMap[p.ProductId] = p
		}

		products, err := s.repo.FindByIDs(ctxTx, productIds)
		if err != nil {
			return err
		}

		for _, p := range products {
			err = p.Dispatch(productMap[p.ID].Qty)
			if err != nil {
				return err
			}
		}

		err = s.repo.UpdateMany(ctxTx, products)
		if err != nil {
			return err
		}

		return s.repo.InsertProcessedEvent(ctx, req.EventID)
	})
}
