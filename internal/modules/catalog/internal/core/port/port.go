package port

import (
	"context"

	"github.com/aburizalpurnama/project-structure/internal/modules/catalog/internal/core/entity"
)

type (
	CreateProductReq struct {
		Name  string
		Price string
		Qty   int
	}

	ProductDTO struct {
		ID       string
		Name     string
		Price    string
		Quantity int
	}

	RestockProductReq struct {
		ProductID string
		Qty       int
	}

	DispatchProductsReq struct {
		EventID  string
		OrderID  string
		Products []ProductDTO
	}

	Service interface {
		CreateProduct(ctx context.Context, req CreateProductReq) (*entity.Product, error)
		RestockProduct(ctx context.Context, req RestockProductReq) error
		DispatchProducts(ctx context.Context, req DispatchProductsReq) error
	}

	TxManager interface {
		RunInTransaction(ctx context.Context, fn func(ctxTx context.Context) error) error
	}

	Repository interface {
		Save(ctx context.Context, product *entity.Product) (int, error)
		FindByID(ctx context.Context, id string) (*entity.Product, error)
		FindByIDs(ctx context.Context, ids []string) ([]*entity.Product, error)
		Update(ctx context.Context, product *entity.Product) error
		UpdateMany(ctx context.Context, products []*entity.Product) error
		CheckIfEventAlreadyProcessed(ctx context.Context, eventID string) (bool, error)
		InsertProcessedEvent(ctx context.Context, eventID string) error
	}

	EventPublisher interface {
		Publish(ctx context.Context, topic string, event any) error
	}
)
